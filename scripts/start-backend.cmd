@echo off
setlocal
set "ROOT=D:\code\devapps\LineDog"
set "GOCACHE=%ROOT%\.go-cache"
set "BACKEND_PORT=8080"
cd /d "%ROOT%\backend"
go run .\cmd\server

