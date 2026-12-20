echo "Setting up gogf.."
go get -u -v github.com/gogf/gf/v2

mkdir -p "src"

echo "package main

import (
    \"fmt\"

    \"github.com/gogf/gf/v2\"
)

func main() {
    fmt.Println(\"Hello GF:\", gf.VERSION)
}" > "src/main.go" && echo "SRC=\"src/main.go\"" > "./conf.sh"
