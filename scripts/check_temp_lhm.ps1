param(
    [int]$warningThreshold = 70,   # Warning if temp > 70°C
    [int]$criticalThreshold = 85,  # Critical if temp > 85°C
    [string]$lhmUrl = "http://localhost:8888"
)

try {
    # Query LHM service for sensor data
    $response = Invoke-RestMethod -Uri "$lhmUrl/api/sensors" -Method Get -TimeoutSec 5
    
    # Extract CPU temperatures
    $cpuTemps = @()
    foreach ($temp in $response.Temperature) {
        if ($temp.Hardware -like "*CPU*" -or $temp.Hardware -like "*Processor*") {
            $cpuTemps += [math]::Round($temp.Value, 1)
        }
    }
    
    # Get GPU temps if available
    $gpuTemps = @()
    foreach ($temp in $response.Temperature) {
        if ($temp.Hardware -like "*GPU*" -or $temp.Hardware -like "*Graphics*") {
            $gpuTemps += [math]::Round($temp.Value, 1)
        }
    }
    
    # Combine all temps for analysis
    $allTemps = $cpuTemps + $gpuTemps
    
    if ($allTemps.Count -gt 0) {
        $maxTemp = ($allTemps | Measure-Object -Maximum).Maximum
        $avgTemp = [math]::Round(($allTemps | Measure-Object -Average).Average, 1)
        $cpuMax = if ($cpuTemps.Count -gt 0) { ($cpuTemps | Measure-Object -Maximum).Maximum } else { 0 }
        $gpuMax = if ($gpuTemps.Count -gt 0) { ($gpuTemps | Measure-Object -Maximum).Maximum } else { 0 }
        
        # Build performance data
        $perfData = "max_temp=$maxTemp avg_temp=$avgTemp"
        if ($cpuMax -gt 0) { $perfData += " cpu_temp=$cpuMax" }
        if ($gpuMax -gt 0) { $perfData += " gpu_temp=$gpuMax" }
        
        if ($maxTemp -ge $criticalThreshold) {
            Write-Host "TEMP CRITICAL - Max temperature ${maxTemp}°C (CPU: ${cpuMax}°C, GPU: ${gpuMax}°C) | $perfData"
            exit 2
        } elseif ($maxTemp -ge $warningThreshold) {
            Write-Host "TEMP WARNING - Max temperature ${maxTemp}°C (CPU: ${cpuMax}°C, GPU: ${gpuMax}°C) | $perfData"
            exit 1
        } else {
            Write-Host "TEMP OK - Max temperature ${maxTemp}°C (avg ${avgTemp}°C) | $perfData"
            exit 0
        }
    } else {
        Write-Host "TEMP UNKNOWN - No temperature data from LHM service | status=no_data"
        exit 3
    }
} catch {
    # If LHM service is not running, fall back to native check
    Write-Host "TEMP UNKNOWN - LHM service unavailable: $_"
    exit 3
}
