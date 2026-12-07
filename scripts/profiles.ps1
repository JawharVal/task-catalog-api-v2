$ErrorActionPreference='Stop'
Set-Location (Join-Path $PSScriptRoot '..')
New-Item -ItemType Directory -Force profiles | Out-Null
$dir=(Resolve-Path profiles).Path
function Check-Go { if($LASTEXITCODE -ne 0){throw 'Go command failed'} }
go test ./internal/handler -run '^TestProfileWorkload$' -count=1 "-cpuprofile=$dir/cpu.prof" "-memprofile=$dir/memory.prof" "-o=$dir/handler.test.exe" -v
Check-Go
go tool pprof -top "$dir/handler.test.exe" "$dir/cpu.prof"
Check-Go
go tool pprof -top -alloc_space "$dir/handler.test.exe" "$dir/memory.prof"
Check-Go
