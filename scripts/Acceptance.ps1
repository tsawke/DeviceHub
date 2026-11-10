param([string]$Hub='http://127.0.0.1:8788',[string]$Data='work/acceptance/hub')
$ErrorActionPreference='Stop'
$projectRoot=Split-Path $PSScriptRoot -Parent
$token=([IO.File]::ReadAllText((Join-Path $projectRoot "$Data/admin.token"))).Trim()
$headers=@{ Authorization="Bearer $token" }
function Invoke-Hub([string]$Path,[string]$Method='GET',$Body=$null) {
    $options=@{ Uri="$Hub/api/$Path";Method=$Method;Headers=$headers }
    if ($null -ne $Body) { $options.ContentType='application/json; charset=utf-8';$options.Body=[Text.Encoding]::UTF8.GetBytes(($Body | ConvertTo-Json -Depth 12 -Compress)) }
    Invoke-RestMethod @options
}
function Wait-Task([string]$ID,[string[]]$Statuses,[int]$Seconds=25) {
    $deadline=[DateTime]::UtcNow.AddSeconds($Seconds)
    do { $task=Invoke-Hub "tasks/$ID";if ($task.status -in $Statuses) { return $task };Start-Sleep -Milliseconds 200 } while ([DateTime]::UtcNow -lt $deadline)
    throw "Task $ID did not reach expected state; current=$($task.status)"
}
$shell=@{name='初版验收 · PowerShell 执行';runtime='shell';script="Write-Output 'PowerShell verified'`n@{ok=`$true; runtime='PowerShell'} | ConvertTo-Json | Set-Content -Encoding utf8 result.json";target='local';timeout_seconds=20;requirements=@{backend='cpu'};output_paths=@('result.json')}
$shellTask=Invoke-Hub 'tasks' 'POST' $shell
$shellResult=Wait-Task $shellTask.id @('succeeded','failed')
if ($shellResult.status -ne 'succeeded') { throw "Shell execution failed: $($shellResult.error)" }
$queued=@{name='初版验收 · 资源条件排队';runtime='python';script="print('must not execute')";target='auto';timeout_seconds=10;requirements=@{backend='cpu';memory_gib=99999};output_paths=@()}
$queueTask=Invoke-Hub 'tasks' 'POST' $queued
Start-Sleep -Seconds 2
if ((Invoke-Hub "tasks/$($queueTask.id)").status -ne 'queued') { throw 'Impossible memory requirement was dispatched.' }
Invoke-Hub "tasks/$($queueTask.id)/cancel" 'POST' | Out-Null
$queueResult=Wait-Task $queueTask.id @('cancelled')
$retry=Invoke-Hub "tasks/$($shellTask.id)/retry" 'POST'
$retryResult=Wait-Task $shellTask.id @('succeeded','failed')
if ($retryResult.attempt -ne 2 -or $retryResult.status -ne 'succeeded') { throw 'Retry attempt preservation failed.' }
$oldLogs=Invoke-Hub "tasks/$($shellTask.id)/logs?attempt=1"
if ($oldLogs.text -notmatch 'PowerShell verified') { throw 'Prior attempt logs missing.' }
$report=[ordered]@{ date=[DateTimeOffset]::Now.ToString('o');version='0.1.0';shell=$shellResult.status;retry_attempt=$retryResult.attempt;queued_constraint=$queueResult.status;previous_attempt_logs=$true;tasks=@($shellTask.id,$queueTask.id) }
$report | ConvertTo-Json -Depth 8 | Set-Content (Join-Path $projectRoot 'work/acceptance/acceptance.json')
$report | ConvertTo-Json -Depth 8
