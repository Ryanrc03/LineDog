$ErrorActionPreference = "Stop"
$base = "http://localhost:8080"

function Pretty($o) { $o | ConvertTo-Json -Depth 5 }

Write-Host "=== 1. Create user A (xiaobai) ==="
$ua = Invoke-RestMethod -Method Post -Uri "$base/api/users" -ContentType "application/json" -Body (@{ nickname="alice"; character="xiaobai" } | ConvertTo-Json)
Pretty $ua

Write-Host "`n=== 2. Create user B (xiaojimao) ==="
$ub = Invoke-RestMethod -Method Post -Uri "$base/api/users" -ContentType "application/json" -Body (@{ nickname="bob"; character="xiaojimao" } | ConvertTo-Json)
Pretty $ub

Write-Host "`n=== 3. A creates a pair ==="
$pair = Invoke-RestMethod -Method Post -Uri "$base/api/pairs/create" -ContentType "application/json" -Body (@{ user_id=$ua.id } | ConvertTo-Json)
Pretty $pair

Write-Host "`n=== 4. B joins the pair ==="
$joined = Invoke-RestMethod -Method Post -Uri "$base/api/pairs/join" -ContentType "application/json" -Body (@{ user_id=$ub.id; code=$pair.code } | ConvertTo-Json)
Pretty $joined

Write-Host "`n=== 5. A sets status to 'working' ==="
$r = Invoke-RestMethod -Method Post -Uri "$base/api/status" -ContentType "application/json" -Body (@{ user_id=$ua.id; status="working" } | ConvertTo-Json)
Pretty $r

Write-Host "`n=== 6. B fetches partner status (expect xiaobai/working) ==="
$ps = Invoke-RestMethod -Uri "$base/api/partner/status?user_id=$($ub.id)"
Pretty $ps
if ($ps.partner_character -ne "xiaobai" -or $ps.partner_status -ne "working") {
    throw "Partner status mismatch"
}

Write-Host "`n=== 7. B sets status to 'sleeping' ==="
Invoke-RestMethod -Method Post -Uri "$base/api/status" -ContentType "application/json" -Body (@{ user_id=$ub.id; status="sleeping" } | ConvertTo-Json) | Out-Null

Write-Host "`n=== 8. A fetches partner status (expect xiaojimao/sleeping) ==="
$ps2 = Invoke-RestMethod -Uri "$base/api/partner/status?user_id=$($ua.id)"
Pretty $ps2
if ($ps2.partner_character -ne "xiaojimao" -or $ps2.partner_status -ne "sleeping") {
    throw "Partner status mismatch"
}

Write-Host "`n=== 9. WebSocket roundtrip ==="
# A opens a WS; B updates status; A should receive partner_status_updated
$wsA = New-Object System.Net.WebSockets.ClientWebSocket
$uri = [Uri]"ws://localhost:8080/ws?user_id=$($ua.id)"
$cts = New-Object System.Threading.CancellationTokenSource
$cts.CancelAfter([TimeSpan]::FromSeconds(5))
$wsA.ConnectAsync($uri, $cts.Token).GetAwaiter().GetResult()
Write-Host "A WebSocket connected: $($wsA.State)"

# Drain any messages pushed on connect (hydration)
function Receive-One($ws, $timeoutMs=2000) {
    $buf = New-Object byte[] 4096
    $seg = [System.ArraySegment[byte]]::new($buf)
    $c = New-Object System.Threading.CancellationTokenSource
    $c.CancelAfter($timeoutMs)
    try {
        $res = $ws.ReceiveAsync($seg, $c.Token).GetAwaiter().GetResult()
        return [System.Text.Encoding]::UTF8.GetString($buf, 0, $res.Count)
    } catch {
        return $null
    }
}

$hydrate = Receive-One $wsA 1500
Write-Host "A hydrate msg: $hydrate"

# Now B updates -> A should get message
Invoke-RestMethod -Method Post -Uri "$base/api/status" -ContentType "application/json" -Body (@{ user_id=$ub.id; status="walking" } | ConvertTo-Json) | Out-Null

$msg = Receive-One $wsA 3000
Write-Host "A received: $msg"
if (-not $msg -or $msg -notmatch '"partner_status":"walking"') {
    throw "Did not receive expected WS message"
}

Write-Host "`n=== All smoke checks passed ==="
