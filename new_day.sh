#!/bin/bash

if [ -z "$1" ] || [ -z "$2" ]; then
    echo "Usage: $0 <year> <day>"
    exit 1
fi

year="$1"
n="$2"
dir="$year/day$n"
pkg="day$n"

if [ ! -d "$year" ]; then
    echo "Year directory '$year' does not exist."
    exit 1
fi

mkdir -p "$dir"

cat > "$dir/solution.go" <<EOF
package $pkg

func Solution(input string) (string, string) {
    // TODO: implement
    return "", ""
}
EOF

cat > "$dir/utils.go" <<EOF
package $pkg
EOF

touch "$dir/input.txt" "$dir/test.txt"

sed -i "" "/^import (/a\\
	\"advent_of_code/$year/day$n\"
" "$year/main.go"

sed -i "" "/^var solutions = map\[string\]func(string) (string, string){/a\\
	\"$n\": day$n.Solution,
" "$year/main.go"
