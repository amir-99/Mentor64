# The same block can appear in several package test binaries. Count it once.
NR == 1 || /internal\/store\/(accounts.sql|arena.sql|academy.sql|imports.sql|analysis.sql|instructor.sql|practice.sql|db|models)\.go:/ { next }
{
  packageName = $1
  sub(/\/[^/]*$/, "", packageName)
  if (!seen[$1]++) {
    statements[packageName] += $2
    total += $2
  }
  if ($3 && !hit[$1]++) {
    executed[packageName] += $2
    covered += $2
  }
}
END {
  for (p in statements) {
    printf "%s %d/%d (%.2f%%)\n", p, executed[p], statements[p], 100*executed[p]/statements[p]
    if (p ~ /\/(account|chess|match|assessment)$/ && executed[p]*10 < statements[p]*9) failed=1
  }
  if (!total) exit 1
  printf "Total %d/%d (%.2f%%)\n", covered, total, 100*covered/total
  exit (failed || covered*5 < total*4)
}
