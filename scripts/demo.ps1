$ErrorActionPreference='Stop'
$base='http://127.0.0.1:18080'
function Post($path,$body){Invoke-RestMethod "$base$path" -Method Post -ContentType 'application/json' -Body ($body|ConvertTo-Json -Compress)}
$before=Invoke-RestMethod "$base/events/stats"
$tag=[guid]::NewGuid().ToString('N').Substring(0,8)
$user=Post '/users' @{name="Student $tag";email="student-$tag@example.com"}
$category=Post '/categories' @{name="Study $tag"}
$task=Post '/tasks' @{title="Task $tag";description='Kafka demo';user_id=$user.id;category_id=$category.id}
Invoke-RestMethod "$base/tasks/$($task.id)/status" -Method Patch -ContentType 'application/json' -Body '{"status":"done"}'
$tasks=Invoke-RestMethod "$base/tasks?status=done"
if(-not ($tasks.id -contains $task.id)){throw 'Task filter failed'}
$users=Invoke-RestMethod "$base/users?name=$tag"
if(-not ($users.id -contains $user.id)){throw 'User filter failed'}
Invoke-RestMethod "$base/tasks/$($task.id)" -Method Delete
$success=$false
for($i=0;$i -lt 45;$i++){
  $after=Invoke-RestMethod "$base/events/stats"
  if(([int]$after.'task.created' -gt [int]$before.'task.created') -and ([int]$after.'task.status_changed' -gt [int]$before.'task.status_changed') -and ([int]$after.'task.deleted' -gt [int]$before.'task.deleted')){$success=$true;break}
  Start-Sleep -Seconds 1
}
$after|ConvertTo-Json
if(-not $success){throw 'Kafka consumer counters did not increase. Check server logs.'}
Write-Host 'Demo passed: CRUD, generic filters and Kafka counters.'
