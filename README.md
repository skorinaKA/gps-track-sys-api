# gps-track-sys-api
golang version of project

go test -coverprofile=coverage.out.tmp ./...
go tool cover -func=coverage.out.tmp
go tool cover -html=coverage.out.tmp
