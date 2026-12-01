@echo off
setlocal
set "SINGULARITY_INSTALL_SOURCE=%~dp0singularity.exe"
powershell.exe -NoProfile -NonInteractive -Command "$ErrorActionPreference = 'Stop'; $destination = Join-Path $env:LOCALAPPDATA 'Singularity\bin'; New-Item -ItemType Directory -Path $destination -Force | Out-Null; Copy-Item -LiteralPath $env:SINGULARITY_INSTALL_SOURCE -Destination (Join-Path $destination 'singularity.exe') -Force; $userPath = [Environment]::GetEnvironmentVariable('Path', 'User'); if (($userPath -split ';') -notcontains $destination) { $updated = ($userPath, $destination | Where-Object { $_ }) -join ';'; [Environment]::SetEnvironmentVariable('Path', $updated, 'User') }; Write-Host ('Installed in ' + $destination); Write-Host 'Open a new terminal and run singularity --help.'"
exit /b %ERRORLEVEL%
