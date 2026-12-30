
$baseUrl = "http://localhost:8080/events"

$developers = @("dev-123", "dev-456", "dev-789")
$tools = @("copilot", "devin", "bedrock")
$months = @("2026-11", "2026-12")

$validEvents = @()
$success = 0
$failed = 0
$invalidRejected = 0

Write-Host "`nPreparando eventos validos..." -ForegroundColor Cyan

foreach ($developer in $developers) {
    foreach ($month in $months) {
        foreach ($tool in $tools) {

            $day = Get-Random -Minimum 5 -Maximum 25
            $hour = Get-Random -Minimum 8 -Maximum 18
            $minute = Get-Random -Minimum 0 -Maximum 60
            $second = Get-Random -Minimum 0 -Maximum 60

            $date = [datetime]::ParseExact(
                "$month-01",
                "yyyy-MM-dd",
                [Globalization.CultureInfo]::InvariantCulture
            )

            $timestamp = $date.AddDays($day - 1).
                AddHours($hour).
                AddMinutes($minute).
                AddSeconds($second)

            $event = @{
                event_id = [guid]::NewGuid().ToString()
                developer_id = $developer
                tool = $tool
                quantity = (Get-Random -Minimum 5 -Maximum 100)
                cost_usd = [math]::Round(
                    (Get-Random -Minimum 100 -Maximum 2000) / 100,
                    2
                )
                timestamp = $timestamp.ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
            }

            $validEvents += $event
        }
    }
}

Write-Host "`nInserindo eventos validos..." -ForegroundColor Cyan

foreach ($event in $validEvents) {
    try {
        $body = $event | ConvertTo-Json
        Invoke-RestMethod -Uri $baseUrl -Method Post -ContentType "application/json" -Body $body | Out-Null

        $success++
        Write-Host "Inserido: $($event.developer_id) - $($event.tool)"
    }
    catch {
        $failed++
        Write-Host "Falha: $($event.developer_id) - $($_.Exception.Message)" -ForegroundColor Red
    }
}

$invalidEvents = @(
    @{
        event_id = [guid]::NewGuid().ToString()
        developer_id = "dev-123"
        tool = "copilot"
        quantity = -10
        cost_usd = 2.50
        timestamp = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
    },
    @{
        event_id = [guid]::NewGuid().ToString()
        developer_id = "dev-123"
        tool = "unknown-tool"
        quantity = 10
        cost_usd = 2.50
        timestamp = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
    },
    @{
        event_id = "id-invalido"
        developer_id = "dev-123"
        tool = "bedrock"
        quantity = 10
        cost_usd = 2.50
        timestamp = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
    }
)

Write-Host "`nTestando eventos invalidos..." -ForegroundColor Yellow

foreach ($event in $invalidEvents) {
    try {
        $body = $event | ConvertTo-Json
        Invoke-RestMethod -Uri $baseUrl -Method Post -ContentType "application/json" -Body $body | Out-Null

        Write-Host "ATENCAO: evento invalido foi aceito!" -ForegroundColor Red
    }
    catch {
        $invalidRejected++
        Write-Host "Evento invalido rejeitado corretamente." -ForegroundColor Green
    }
}

Write-Host "`n========== RESUMO ==========" -ForegroundColor Cyan
Write-Host "Eventos validos aceitos: $success"
Write-Host "Falhas de insercao: $failed"
Write-Host "Eventos invalidos rejeitados: $invalidRejected"
