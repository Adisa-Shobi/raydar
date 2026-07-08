import logging
import threading
import time
from contextlib import contextmanager
from gliner2 import GLiNER2
from app.core.config import MODEL_NAME, QUANTIZE_MODEL
from app.models.schemas import Entity

logger = logging.getLogger(__name__)


class GLiNERService:
    """
    Encapsulates the GLiNER ML Model and manages the PyTorch threading lock
    to prevent CPU thrashing during concurrent API requests.
    """

    def __init__(self):
        self._model = None
        self._lock = threading.Lock()

    @contextmanager
    def _timed_lock(self, op: str):
        # DEBUG-only: separates "waiting for another inference to finish"
        # from "the model call itself was slow" - set LOG_LEVEL=debug to see
        # these, drop back to info once you're done diagnosing.
        wait_start = time.monotonic()
        with self._lock:
            wait_ms = (time.monotonic() - wait_start) * 1000
            call_start = time.monotonic()
            yield
            call_ms = (time.monotonic() - call_start) * 1000
        logger.debug(
            "%s: waited %.1fms for lock, inference took %.1fms", op, wait_ms, call_ms
        )

    def load_model(self):
        if not self._model:
            with self._lock:
                # Double-check inside the lock to prevent a race condition
                if not self._model:
                    logger.info("Loading %s...", MODEL_NAME)
                    self._model = GLiNER2.from_pretrained(
                        MODEL_NAME,
                        trust_remote_code=False,
                        quantize=QUANTIZE_MODEL,
                    )
                    logger.info("Model loaded and ready.")

    def unload_model(self):
        self._model = None

    def is_loaded(self) -> bool:
        return self._model is not None

    def extract_entities(
        self, text: str, schema_entities: dict, threshold: float
    ) -> dict:
        with self._timed_lock("extract_entities"):
            return self._model.extract_entities(
                text,
                schema_entities,
                include_spans=True,
                include_confidence=True,
                threshold=threshold,
            )

    def extract_entities_from_chunks(
        self,
        chunks: list[tuple[str, int]],
        label_map: dict,
        schema_entities: dict,
        threshold: float,
    ) -> list[Entity]:
        all_entities: list[Entity] = []

        for chunk_text_str, global_offset in chunks:
            result = self.extract_entities(chunk_text_str, schema_entities, threshold)

            for type_key, spans in result.get("entities", {}).items():
                original_label = str(label_map.get(type_key) or type_key.upper())
                for span in spans:
                    if isinstance(span, dict):
                        entity_text = span.get("text", "").strip()
                        if not entity_text:
                            continue

                        local_start = span.get("start", 0)
                        local_end = span.get("end", 0)

                        all_entities.append(
                            Entity(
                                label=original_label,
                                text=entity_text,
                                start=global_offset + local_start,
                                end=global_offset + local_end,
                                score=round(span.get("confidence", 0.0), 4),
                            )
                        )

        # Proper Score-based NMS Deduplication
        all_entities.sort(key=lambda x: x.score, reverse=True)
        merged = []
        for e in all_entities:
            overlap = False
            for kept in merged:
                if e.start < kept.end and e.end > kept.start:
                    overlap = True
                    break
            if not overlap:
                merged.append(e)

        merged.sort(key=lambda x: x.start)
        return merged

    def extract(
        self,
        chunks: list[tuple[str, int]],
        fields: dict,
        classifications: dict,
        threshold: float,
    ) -> dict:
        if not chunks:
            if not classifications:
                return {}
            return {"fields": {}, "confidences": {}, "classifications": {}}

        schema = self._model.create_schema()
        builder = schema.structure("record")
        for name, f in fields.items():
            builder.field(
                name,
                dtype="list" if f.type == "list" else "str",
                description=f.description,
            )
        for task, labels in classifications.items():
            schema.classification(task, labels)

        # 1. Initialize with first chunk
        first_chunk_text, _ = chunks[0]
        with self._timed_lock(f"extract chunk 1/{len(chunks)}"):
            raw_result = self._model.extract(
                first_chunk_text, schema, threshold=threshold, include_confidence=True
            )
        merged_fields, merged_confs, merged_cls = self._normalize_structured_extraction(
            raw_result, classifications
        )

        # 2. Process remaining chunks
        for i, (chunk_text_str, _) in enumerate(chunks[1:], start=2):
            with self._timed_lock(f"extract chunk {i}/{len(chunks)}"):
                raw_result = self._model.extract(
                    chunk_text_str, schema, threshold=threshold, include_confidence=True
                )
            c_fields, c_confs, c_cls = self._normalize_structured_extraction(
                raw_result, classifications
            )
            self._merge_chunk_results(
                merged_fields, merged_confs, merged_cls, c_fields, c_confs, c_cls
            )

        if not classifications:
            return merged_fields
        return {
            "fields": merged_fields,
            "confidences": merged_confs,
            "classifications": merged_cls,
        }

    @staticmethod
    def _merge_chunk_results(fields, confs, cls, c_fields, c_confs, c_cls):
        """Merge one chunk's results: highest confidence wins per field/task,
        list fields are unioned safely."""
        for k, v in c_fields.items():
            if v is None:
                continue
            cur = fields.get(k)
            conf = c_confs.get(k)

            if isinstance(cur, list) and isinstance(v, list):
                seen = {str(x).strip().lower() for x in cur if x is not None}
                for item in v:
                    if item is not None:
                        norm_item = str(item).strip().lower()
                        if norm_item not in seen:
                            cur.append(item)
                            seen.add(norm_item)
                if conf is not None and conf > confs.get(k, 0.0):
                    confs[k] = conf
            elif cur is None or (conf is not None and conf > confs.get(k, 0.0)):
                fields[k] = v
                if conf is not None:
                    confs[k] = conf

        for task, res in c_cls.items():
            cur_cls = cls.get(task)
            if cur_cls is None or res["confidence"] > cur_cls["confidence"]:
                cls[task] = res

    def _normalize_structured_extraction(
        self, raw_result: dict, requested_classifications: dict
    ) -> tuple[dict, dict, dict]:
        record_list = raw_result.get("record", [])
        if isinstance(record_list, dict):
            record_list = [record_list]
        first_record = record_list[0] if record_list else {}

        fields_out = {}
        confidences_out = {}

        for k, v in first_record.items():
            if isinstance(v, dict):
                fields_out[k] = v.get("text")
                conf = v.get("confidence")
            elif isinstance(v, list) and len(v) > 0 and isinstance(v[0], dict):
                fields_out[k] = [item.get("text") for item in v]
                conf = v[0].get("confidence")
            else:
                fields_out[k] = v
                conf = None
            # A field the model didn't find must not contribute certainty to
            # downstream confidence averages.
            if fields_out[k] is not None and isinstance(conf, (int, float)):
                confidences_out[k] = conf

        classifications_out = {}
        for task in requested_classifications.keys():
            task_res = raw_result.get(task)
            if isinstance(task_res, dict) and task_res.get("label") is not None:
                classifications_out[task] = {
                    "label": task_res["label"],
                    "confidence": task_res.get("confidence") or 0.0,
                }
            elif isinstance(task_res, str):
                classifications_out[task] = {
                    "label": task_res,
                    "confidence": 1.0,
                }

        return fields_out, confidences_out, classifications_out


# Singleton instance
gliner_service = GLiNERService()
