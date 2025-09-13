param(
    [int]$warningThreshold = 70,   # Warning if CPU usage > 70%
    [int]$criticalThreshold = 90   # Critical if CPU usage > 90%
)

try {
    # Get CPU usage percentage
    $cpuCounter = Get-Counter '\Processor(_Total)\% Processor Time' -ErrorAction Stop
    $cpuUsage = [math]::Round($cpuCounter.CounterSamples[0].CookedValue, 2)
    
    # Get process count
    $processCount = (Get-Process).Count
    
    # Get top CPU consuming processes
    $topProcesses = Get-Process | Sort-Object CPU -Descending | Select-Object -First 3
    $topProcessNames = ($topProcesses | ForEach-Object { "$($_.ProcessName):$([math]::Round($_.CPU, 0))" }) -join ', '
    
    if ($cpuUsage -ge $criticalThreshold) {
        Write-Host "CPU CRITICAL - CPU usage at ${cpuUsage}% (${processCount} processes) | cpu_usage=${cpuUsage}% process_count=$processCount"
        exit 2
    } elseif ($cpuUsage -ge $warningThreshold) {
        Write-Host "CPU WARNING - CPU usage at ${cpuUsage}% (${processCount} processes) | cpu_usage=${cpuUsage}% process_count=$processCount"
        exit 1
    } else {
        Write-Host "CPU OK - CPU usage at ${cpuUsage}% (${processCount} processes) | cpu_usage=${cpuUsage}% process_count=$processCount"
        exit 0
    }
} catch {
    Write-Host "CPU UNKNOWN - Failed to get CPU usage: $_"
    exit 3
}
