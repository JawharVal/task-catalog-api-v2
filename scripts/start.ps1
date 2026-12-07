$ErrorActionPreference='Stop'
Set-Location (Join-Path $PSScriptRoot '..')
docker compose up -d
if($LASTEXITCODE -ne 0){throw 'Docker Compose failed'}
$ready=$false
for($i=0;$i -lt 120;$i++){
  try { $topics=Invoke-RestMethod 'http://127.0.0.1:8082/topics' -TimeoutSec 3; if($topics -contains 'task-events'){$ready=$true;break} } catch {}
  Start-Sleep -Seconds 2
}
if(-not $ready){throw 'Kafka REST Proxy is not ready. Check docker compose logs.'}
$ready=$false
for($i=0;$i -lt 30;$i++){
  docker compose exec -T postgres pg_isready -U postgres -d task_catalog *> $null
  if($LASTEXITCODE -eq 0){$ready=$true;break}; Start-Sleep -Seconds 2
}
if(-not $ready){throw 'PostgreSQL is not ready'}
go mod download
if($LASTEXITCODE -ne 0){throw 'Go dependency download failed'}
go run ./cmd/server
