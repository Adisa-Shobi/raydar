import threading
from gliner2 import GLiNER2
from app.core.config import MODEL_NAME, CHUNK_SIZE, CHUNK_OVERLAP
from app.models.schemas import Entity


class GLiNERService:
    """
    Encapsulates the GLiNER ML Model and manages the PyTorch threading lock
    to prevent CPU thrashing during concurrent API requests.
    """

    def __init__(self):
        self._model = None
        self._lock = threading.Lock()

    def load_model(self):
        if not self._model:
            with self._lock:
                # Double-check inside the lock to prevent a race condition
                if not self._model:
                    print(f"Loading {MODEL_NAME}...", flush=True)
                    self._model = GLiNER2.from_pretrained(
                        MODEL_NAME, trust_remote_code=False
                    )
                    print("Model loaded and ready.", flush=True)

    def unload_model(self):
        self._model = None

    def is_loaded(self) -> bool:
        return self._model is not None

    def extract_entities(
        self, text: str, schema_entities: dict, threshold: float
    ) -> dict:
        with self._lock:
            return self._model.extract_entities(
                text,
                schema_entities,
                include_spans=True,
                include_confidence=True,
                threshold=threshold,
            )

    def extract_entities_from_chunks(
        self,
        chunks: list[str],
        label_map: dict,
        schema_entities: dict,
        threshold: float,
    ) -> list[Entity]:
        unique_entities: dict[str, Entity] = {}
        global_offset = 0

        for chunk in chunks:
            result = self.extract_entities(chunk, schema_entities, threshold)

            for type_key, spans in result.get("entities", {}).items():
                original_label = str(label_map.get(type_key) or type_key.upper())
                for span in spans:
                    if isinstance(span, dict):
                        entity_text = span.get("text", "").strip()
                        if not entity_text:
                            continue

                        local_start = span.get("start", 0)
                        local_end = span.get("end", 0)

                        if entity_text not in unique_entities:
                            unique_entities[entity_text] = Entity(
                                label=original_label,
                                text=entity_text,
                                start=global_offset + local_start,
                                end=global_offset + local_end,
                                score=round(span.get("confidence", 0.0), 4),
                            )

            global_offset += CHUNK_SIZE - CHUNK_OVERLAP

        return list(unique_entities.values())

    def extract(
        self, chunks: list[str], fields: dict, classifications: dict, threshold: float
    ) -> dict:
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

        merged_fields: dict = {}
        merged_confs: dict = {}
        merged_cls: dict = {}
        for chunk in chunks:
            with self._lock:
                raw_result = self._model.extract(
                    chunk, schema, threshold=threshold, include_confidence=True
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
        list fields are unioned."""
        for k, v in c_fields.items():
            cur = fields.get(k)
            conf = c_confs.get(k)
            if v is None:
                fields.setdefault(k, None)
            elif isinstance(cur, list) and isinstance(v, list):
                fields[k] = cur + [x for x in v if x not in cur]
                if conf is not None and conf > confs.get(k, 0.0):
                    confs[k] = conf
            elif cur is None or (conf is not None and conf > confs.get(k, 0.0)):
                fields[k] = v
                if conf is not None:
                    confs[k] = conf
        for task, res in c_cls.items():
            cur = cls.get(task)
            if cur is None or res["confidence"] > cur["confidence"]:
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
