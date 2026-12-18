# go get github.com/princjef/gomarkdoc/cmd/gomarkdoc

rm -rf ./wiki/generated
go run ./cli/wiki --src ./engine/... --out ./wiki/generated

# go run github.com/princjef/gomarkdoc/cmd/gomarkdoc ./engine/./... > wiki/engine.md