#!/bin/sh
# Go One, 17-erros-que-embrulham
set -e
cd leme
go vet .
go run .
