param(
    [Parameter(Mandatory=$true)]
    [string]$drive,
    [int]$warningThreshold = 80,   # Warning if disk usage > 80%
    [int]$criticalThreshold = 90   # Critical if disk usage > 90%
)

try {
    # Ensure drive letter format
    if ($drive -notmatch ':$') {
        $drive = "${drive}:"
    }
    
    # Get disk information
    $disk = Get-PSDrive -Name $drive.Replace(':', '') -ErrorAction Stop
    $totalGB = [math]::Round($disk.Used / 1GB + $disk.Free / 1GB, 2)
    $usedGB = [math]::Round($disk.Used / 1GB, 2)
    $freeGB = [math]::Round($disk.Free / 1GB, 2)
    $usagePercent = [math]::Round(($usedGB / $totalGB) * 100, 2)
    
    if ($usagePercent -ge $criticalThreshold) {
        Write-Host "DISK CRITICAL - Drive $drive usage at ${usagePercent}% (${usedGB}GB/${totalGB}GB, ${freeGB}GB free) | disk_usage=${usagePercent}% used_gb=${usedGB} total_gb=${totalGB} free_gb=${freeGB}"
        exit 2
    } elseif ($usagePercent -ge $warningThreshold) {
        Write-Host "DISK WARNING - Drive $drive usage at ${usagePercent}% (${usedGB}GB/${totalGB}GB, ${freeGB}GB free) | disk_usage=${usagePercent}% used_gb=${usedGB} total_gb=${totalGB} free_gb=${freeGB}"
        exit 1
    } else {
        Write-Host "DISK OK - Drive $drive usage at ${usagePercent}% (${usedGB}GB/${totalGB}GB, ${freeGB}GB free) | disk_usage=${usagePercent}% used_gb=${usedGB} total_gb=${totalGB} free_gb=${freeGB}"
        exit 0
    }
} catch {
    Write-Host "DISK UNKNOWN - Failed to get disk usage for drive ${drive}: $_"
    exit 3
}
