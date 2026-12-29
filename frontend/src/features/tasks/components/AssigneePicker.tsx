import { useState } from "react";
import { Button } from "@/components/ui/button";
import type { ProjectMember } from "@/features/projects/types";
import { assigneeName } from "../assigneeName";

interface AssigneePickerProps {
  members: ProjectMember[] | undefined;
  value: number[];
  saving: boolean;
  onSave: (userIds: number[]) => void;
  onCancel: () => void;
}

export function AssigneePicker({ members, value, saving, onSave, onCancel }: AssigneePickerProps) {
  const [selected, setSelected] = useState(value);
  // Assignee yang sudah keluar atau menjadi observer tetap tampil supaya bisa dilepas.
  const options = [
    ...new Set([...(members ?? []).filter((m) => m.project_role !== "OBSERVER").map((m) => m.user_id), ...value]),
  ];

  return (
    <fieldset disabled={saving || !members} className="min-w-0 space-y-3">
      <legend className="sr-only">Pilih assignee</legend>
      <div className="flex flex-wrap gap-x-5 gap-y-2">
        {options.map((id) => (
          <label key={id} className="flex cursor-pointer items-center gap-2 text-[13px]">
            <input
              type="checkbox"
              checked={selected.includes(id)}
              onChange={(e) => setSelected(e.target.checked ? [...selected, id] : selected.filter((s) => s !== id))}
            />
            {assigneeName(members, id)}
          </label>
        ))}
      </div>
      <div className="flex gap-2">
        <Button size="sm" variant="primary" onClick={() => onSave(selected)}>
          Simpan
        </Button>
        <Button size="sm" variant="outline" onClick={onCancel}>
          Batal
        </Button>
      </div>
    </fieldset>
  );
}
