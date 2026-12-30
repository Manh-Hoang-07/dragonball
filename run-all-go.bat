@echo off
REM ============================================================
REM  Dragonball - MOT cua so duy nhat cho 11 service Go.
REM  Supervisor PowerShell (run-all-go.ps1) build + khoi dong +
REM  tat tat ca service khi ban nhan Ctrl+C.
REM  Luu y: Start-Process -WindowStyle Hidden cho exe van mo tab
REM  trong Windows Terminal neu terminal dang mo - script khong
REM  su dung PowerShell con de tranh tao 11 tab; neu Terminal van
REM  mo tab cho exe thi tat tab do la tab cua no, khong phai cua
REM  supervisor (mo tab moi chi khi chay run-all-go.bat).
REM ============================================================
setlocal
cd /d "%~dp0"
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0run-all-go.ps1"
echo.
echo Da dung tat ca service. Nhan phim bat ky de dong cua so.
pause >nul
endlocal
