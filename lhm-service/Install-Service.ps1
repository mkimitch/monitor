# PowerShell script to set up LHM Service as a scheduled task with admin privileges
param(
    [string]$ServicePath = "$PSScriptRoot\bin\Release\net8.0\win-x64\LhmService.exe"
)

# Check if running as admin
if (-NOT ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole] "Administrator")) {
    Write-Host "This script requires Administrator privileges. Please run as Administrator." -ForegroundColor Red
    exit 1
}

$taskName = "LHM-Service-Monitor"
$description = "LibreHardwareMonitor service for system monitoring"

# Remove existing task if it exists
Unregister-ScheduledTask -TaskName $taskName -Confirm:$false -ErrorAction SilentlyContinue

# Create scheduled task to run at startup with highest privileges
$action = New-ScheduledTaskAction -Execute $ServicePath -WorkingDirectory (Split-Path $ServicePath)
$trigger = New-ScheduledTaskTrigger -AtStartup
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -LogonType ServiceAccount -RunLevel Highest
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)

Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Description $description

Write-Host "LHM Service scheduled task created successfully!" -ForegroundColor Green
Write-Host "Starting the service now..." -ForegroundColor Yellow

Start-ScheduledTask -TaskName $taskName

Start-Sleep -Seconds 2

# Check if task is running
$task = Get-ScheduledTask -TaskName $taskName
if ($task.State -eq "Running") {
    Write-Host "LHM Service is running!" -ForegroundColor Green
    Write-Host "Test the service at: http://localhost:8888/api/sensors" -ForegroundColor Cyan
} else {
    Write-Host "Failed to start LHM Service. Check Event Viewer for details." -ForegroundColor Red
}
