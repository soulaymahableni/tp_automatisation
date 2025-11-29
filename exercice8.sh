find . -type f -printf "%s\t%p\n" | sort -nr | head -n 5 | awk '{printf "%s bytes\t%s\n", $1, $2}'
