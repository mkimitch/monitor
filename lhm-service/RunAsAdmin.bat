@echo off
cd /d "%~dp0"
echo Starting LHM Service with admin privileges...
bin\Release\net8.0\win-x64\LhmService.exe
