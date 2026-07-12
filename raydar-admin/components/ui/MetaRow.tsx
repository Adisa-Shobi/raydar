export function MetaRow({
  label,
  value,
  mono,
  truncate,
}: {
  label: string;
  value: string;
  mono?: boolean;
  truncate?: boolean;
}) {
  return (
    <div className="flex items-start justify-between gap-4">
      <span className="text-xs text-on-surface-variant shrink-0 w-32">{label}</span>
      <span
        className={`text-xs text-on-surface text-right ${truncate ? "truncate" : "break-all"} ${mono ? "font-mono" : ""}`}
      >
        {value}
      </span>
    </div>
  );
}
