param(
    [int]$warningThreshold = 80,   # Warning if any disk usage > 80%
    [int]$criticalThreshold = 90   # Critical if any disk usage > 90%
)

try {
    # Get all fixed drives (local hard drives)
    $drives = Get-PSDrive -PSProvider FileSystem | Where-Object { $_.Used -ne $null }
    
    $worstStatus = 0  # Start with OK
    $criticalDrives = @()
    $warningDrives = @()
    $okDrives = @()
    $allMetrics = @()
    
    foreach ($drive in $drives) {
        $driveName = $drive.Name + ":"
        $totalGB = [math]::Round(($drive.Used + $drive.Free) / 1GB, 2)
        $usedGB = [math]::Round($drive.Used / 1GB, 2)
        $freeGB = [math]::Round($drive.Free / 1GB, 2)
        
        if ($totalGB -eq 0) { continue }  # Skip if drive has no capacity
        
        $usagePercent = [math]::Round(($usedGB / $totalGB) * 100, 2)
        
        # Collect metrics for performance data
        $allMetrics += "${driveName}_usage=${usagePercent}%"
        
        if ($usagePercent -ge $criticalThreshold) {
            $criticalDrives += "$driveName(${usagePercent}%)"
            if ($worstStatus -lt 2) { $worstStatus = 2 }
        } elseif ($usagePercent -ge $warningThreshold) {
            $warningDrives += "$driveName(${usagePercent}%)"
            if ($worstStatus -lt 1) { $worstStatus = 1 }
        } else {
            $okDrives += "$driveName(${usagePercent}%)"
        }
    }
    
    # Build output message
    $statusText = ""
    $metricsText = $allMetrics -join " "
    
    if ($worstStatus -eq 2) {
        $statusText = "DISK CRITICAL - Critical: $($criticalDrives -join ', ')"
        if ($warningDrives.Count -gt 0) {
            $statusText += "; Warning: $($warningDrives -join ', ')"
        }
        if ($okDrives.Count -gt 0) {
            $statusText += "; OK: $($okDrives -join ', ')"
        }
        Write-Host "$statusText | $metricsText"
        exit 2
    } elseif ($worstStatus -eq 1) {
        $statusText = "DISK WARNING - Warning: $($warningDrives -join ', ')"
        if ($okDrives.Count -gt 0) {
            $statusText += "; OK: $($okDrives -join ', ')"
        }
        Write-Host "$statusText | $metricsText"
        exit 1
    } else {
        $statusText = "DISK OK - All drives healthy: $($okDrives -join ', ')"
        Write-Host "$statusText | $metricsText"
        exit 0
    }
} catch {
    Write-Host "DISK UNKNOWN - Failed to get disk usage: $_"
    exit 3
}
