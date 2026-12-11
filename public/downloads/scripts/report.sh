#!/usr/bin/env hail
# Counts the words of each file, with the features of bash 5.
declare -A count
mapfile -t files < <(printf '%s\n' a.txt b.txt)
for f in "${files[@]}"; do
  read -r n _ < <(wc -w "$f")
  count[$f]=$n
done
for f in "${!count[@]}"; do printf '%-6s %3d\n' "$f" "${count[$f]}"; done | sort
printf -v total '%d' "$(( count[a.txt] + count[b.txt] ))"
echo "total: ${total} words, ${#files[@]} files"
