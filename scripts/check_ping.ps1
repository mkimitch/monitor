param(
    [Parameter(Mandatory=$true)]
    [string]$target,
    [int]$count = 4,
    [int]$warningLoss = 25,   # Warning if packet loss >= 25%
    [int]$criticalLoss = 50,  # Critical if packet loss >= 50%
    [int]$warningMs = 100,    # Warning if avg response time > 100ms
    [int]$criticalMs = 200    # Critical if avg response time > 200ms
)

try {
    $ping = Test-Connection -ComputerName $target -Count $count -ErrorAction Stop
    
    $sent = $count
    $received = $ping.Count
    $lost = $sent - $received
    $lossPercent = [math]::Round(($lost / $sent) * 100)
    
    if ($received -gt 0) {
        $avgTime = [math]::Round(($ping | Measure-Object -Property ResponseTime -Average).Average)
        $minTime = ($ping | Measure-Object -Property ResponseTime -Minimum).Minimum
        $maxTime = ($ping | Measure-Object -Property ResponseTime -Maximum).Maximum
    } else {
        $avgTime = 0
        $minTime = 0
        $maxTime = 0
    }
    
    # Determine status based on packet loss and response time
    if ($lossPercent -eq 100) {
        Write-Host "PING CRITICAL - $target is unreachable, 100% packet loss"
        exit 2
    } elseif ($lossPercent -ge $criticalLoss -or $avgTime -ge $criticalMs) {
        Write-Host "PING CRITICAL - ${target}: ${lossPercent}% loss, avg ${avgTime}ms | packet_loss=${lossPercent}% response_time=${avgTime}ms"
        exit 2
    } elseif ($lossPercent -ge $warningLoss -or $avgTime -ge $warningMs) {
        Write-Host "PING WARNING - ${target}: ${lossPercent}% loss, avg ${avgTime}ms | packet_loss=${lossPercent}% response_time=${avgTime}ms"
        exit 1
    } else {
        Write-Host "PING OK - ${target}: ${lossPercent}% loss, avg ${avgTime}ms | packet_loss=${lossPercent}% response_time=${avgTime}ms"
        exit 0
    }
} catch {
    Write-Host "PING CRITICAL - Failed to ping $target : $_"
    exit 2
}
