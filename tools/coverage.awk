FILENAME == ARGV[1] { exempt[$0] = 1; next }
$1 ~ /^ownscout/ {
    functions++
    if ($NF != "0.0%") next
    key = $1 $2
    sub(/:[0-9]+:/, ":", key)
    matched = (key in exempt)
    for (e in exempt) {
        if (substr(e, length(e)) == "*" && index(key, substr(e, 1, length(e) - 1)) == 1) {
            matched = 1
            break
        }
    }
    if (matched) justified[++j] = $1 $2
    else unexplained[++u] = $1 $2
}
END {
    if (!functions) {
        print "coverage: no OwnScout functions in coverage data"
        exit 1
    }
    print "--- never executed, exempt and justified ---"
    for (i = 1; i <= j; i++) print "  " justified[i]
    print "--- never executed, UNEXPLAINED ---"
    for (i = 1; i <= u; i++) print "  " unexplained[i]
    if (u) {
        print "coverage: unexplained never-executed function: add a corpus case, delete the code, or add it to COVER_EXEMPT with a reason"
        exit 1
    }
    print "coverage: every never-executed function is accounted for"
}
