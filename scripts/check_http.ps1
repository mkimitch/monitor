param(
    [Parameter(Mandatory=$true)]
    [string]$url,
    [int]$warningTime = 1000,  # Warning if response time > 1000ms
    [int]$criticalTime = 3000  # Critical if response time > 3000ms
)

try {
    $start = Get-Date
    $response = Invoke-WebRequest -Uri $url -UseBasicParsing -TimeoutSec 10
    $duration = ((Get-Date) - $start).TotalMilliseconds
    
    $status = $response.StatusCode
    $durationRounded = [math]::Round($duration)
    
    if ($status -eq 200) {
        if ($duration -gt $criticalTime) {
            Write-Host "HTTP CRITICAL - $url responded in ${durationRounded}ms | response_time=${durationRounded}ms"
            exit 2
        } elseif ($duration -gt $warningTime) {
            Write-Host "HTTP WARNING - $url responded in ${durationRounded}ms | response_time=${durationRounded}ms"
            exit 1
        } else {
            Write-Host "HTTP OK - $url responded in ${durationRounded}ms | response_time=${durationRounded}ms"
            exit 0
        }
    } else {
        Write-Host "HTTP CRITICAL - $url returned status code $status"
        exit 2
    }
} catch {
    Write-Host "HTTP CRITICAL - Failed to connect to $url : $_"
    exit 2
}
