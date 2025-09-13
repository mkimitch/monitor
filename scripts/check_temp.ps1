param(
    [int]$warningThreshold = 70,   # Warning if temp > 70°C
    [int]$criticalThreshold = 85   # Critical if temp > 85°C
)

try {
    # Note: Windows doesn't natively expose temperature sensors well
    # Most desktop PCs need third-party tools like Open Hardware Monitor, Core Temp, or HWiNFO
    
    $temps = @()
    $message = ""
    
    # Try MSAcpi_ThermalZoneTemperature (mainly laptops)
    try {
        $thermalZone = Get-WmiObject MSAcpi_ThermalZoneTemperature -Namespace "root/wmi" -ErrorAction Stop
        foreach ($temp in $thermalZone) {
            $currentTempKelvin = $temp.CurrentTemperature / 10
            $currentTempCelsius = $currentTempKelvin - 273.15
            if ($currentTempCelsius -gt 0 -and $currentTempCelsius -lt 150) {  # Sanity check
                $temps += [math]::Round($currentTempCelsius, 1)
            }
        }
    } catch {
        # Expected on most desktop systems
    }
    
    # If we found valid temperatures
    if ($temps.Count -gt 0) {
        $avgTemp = [math]::Round(($temps | Measure-Object -Average).Average, 1)
        $maxTemp = ($temps | Measure-Object -Maximum).Maximum
        
        if ($maxTemp -ge $criticalThreshold) {
            Write-Host "TEMP CRITICAL - System temperature at ${maxTemp}°C (avg ${avgTemp}°C) | max_temp=${maxTemp} avg_temp=${avgTemp}"
            exit 2
        } elseif ($maxTemp -ge $warningThreshold) {
            Write-Host "TEMP WARNING - System temperature at ${maxTemp}°C (avg ${avgTemp}°C) | max_temp=${maxTemp} avg_temp=${avgTemp}"
            exit 1
        } else {
            Write-Host "TEMP OK - System temperature at ${maxTemp}°C (avg ${avgTemp}°C) | max_temp=${maxTemp} avg_temp=${avgTemp}"
            exit 0
        }
    } else {
        # Temperature monitoring not available without third-party tools on most Windows systems
        # This is normal and expected on desktop PCs
        Write-Host "TEMP OK - Native sensors unavailable (normal for Windows desktops) | status=no_sensors"
        exit 0  # Return OK instead of UNKNOWN to avoid false alerts
    }
} catch {
    Write-Host "TEMP UNKNOWN - Failed to get temperature data: $_"
    exit 3
}
