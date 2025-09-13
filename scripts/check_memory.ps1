param(
    [int]$warningThreshold = 80,   # Warning if memory usage > 80%
    [int]$criticalThreshold = 90   # Critical if memory usage > 90%
)

try {
    # Get memory information
    $os = Get-CimInstance -ClassName Win32_OperatingSystem
    $totalMemoryGB = [math]::Round($os.TotalVisibleMemorySize / 1MB, 2)
    $freeMemoryGB = [math]::Round($os.FreePhysicalMemory / 1MB, 2)
    $usedMemoryGB = [math]::Round($totalMemoryGB - $freeMemoryGB, 2)
    $usagePercent = [math]::Round(($usedMemoryGB / $totalMemoryGB) * 100, 2)
    
    # Get top memory consuming processes
    $topProcesses = Get-Process | Sort-Object WorkingSet -Descending | Select-Object -First 3
    $topProcessNames = ($topProcesses | ForEach-Object { 
        "$($_.ProcessName):$([math]::Round($_.WorkingSet / 1MB, 0))MB" 
    }) -join ', '
    
    if ($usagePercent -ge $criticalThreshold) {
        Write-Host "MEMORY CRITICAL - Memory usage at ${usagePercent}% (${usedMemoryGB}GB/${totalMemoryGB}GB) | memory_usage=${usagePercent}% used_gb=${usedMemoryGB} total_gb=${totalMemoryGB}"
        exit 2
    } elseif ($usagePercent -ge $warningThreshold) {
        Write-Host "MEMORY WARNING - Memory usage at ${usagePercent}% (${usedMemoryGB}GB/${totalMemoryGB}GB) | memory_usage=${usagePercent}% used_gb=${usedMemoryGB} total_gb=${totalMemoryGB}"
        exit 1
    } else {
        Write-Host "MEMORY OK - Memory usage at ${usagePercent}% (${usedMemoryGB}GB/${totalMemoryGB}GB) | memory_usage=${usagePercent}% used_gb=${usedMemoryGB} total_gb=${totalMemoryGB}"
        exit 0
    }
} catch {
    Write-Host "MEMORY UNKNOWN - Failed to get memory usage: $_"
    exit 3
}
