#!/usr/bin/env bash
# Source from a repository-root build to retain upstream redistribution notices.
copy_vpn20_licenses() {
  local output="$1" module directory target file
  mkdir -p "$output"
  while IFS='|' read -r module directory; do
    [[ -d "$directory" ]] || continue
    target="$output/${module//\//_}"
    for file in "$directory"/LICENSE* "$directory"/COPYING* "$directory"/NOTICE*; do
      [[ -f "$file" ]] || continue
      mkdir -p "$target"; cp "$file" "$target/"
    done
  done < <(go list -m -f '{{.Path}}|{{.Dir}}' all)
  if [[ -d web/node_modules ]]; then
    python3 - "$output/npm" <<'PY'
import pathlib, shutil, sys
out=pathlib.Path(sys.argv[1])
for source in pathlib.Path('web/node_modules').rglob('*'):
    if source.is_file() and source.name.upper().startswith(('LICENSE','NOTICE','COPYING','COPYRIGHT')):
        target=out/source.relative_to('web/node_modules');target.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(source,target)
PY
  fi
}
