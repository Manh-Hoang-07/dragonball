@echo off
setlocal EnableExtensions
REM ============================================================
REM  Dragonball - Mo game (click vao de chay)
REM  1) Kiem tra backend (gateway :3000). Chua len thi tu khoi dong
REM     11 service Go bang run-all-go.ps1 (cua so nho, chay nen).
REM  2) Tim JDK 17 (hoac JDK 21) de chay gradle.
REM  3) Chay :lwjgl3:run.
REM ============================================================
set "ROOT=%~dp0"
set "CLIENT=%ROOT%frontend\ngoc-rong-online"
cd /d "%CLIENT%" || (echo Khong tim thay thu muc client: %CLIENT% & pause & exit /b 1)

REM ---- 1) Backend ----
powershell -NoProfile -Command "try{ (Invoke-WebRequest -Uri 'http://localhost:3000/health' -UseBasicParsing -TimeoutSec 3).StatusCode -eq 200; exit 0 }catch{ exit 1 }" >nul 2>&1
if not errorlevel 1 goto :backend_ok

echo Backend chua len. Khoi dong 11 service Go (co the mat 1-2 phut lan dau)...
start "Dragonball Backend" /min powershell -NoProfile -ExecutionPolicy Bypass -File "%ROOT%run-all-go.ps1"
for /L %%i in (1,1,60) do (
    timeout /t 3 /nobreak >nul
    powershell -NoProfile -Command "try{ (Invoke-WebRequest -Uri 'http://localhost:3000/health' -UseBasicParsing -TimeoutSec 3).StatusCode -eq 200; exit 0 }catch{ exit 1 }" >nul 2>&1
    if not errorlevel 1 goto :backend_ok
)
echo Khong len backend sau 180 giay. Kiem tra cua so "Dragonball Backend" hoac thu muc logs.
pause
exit /b 1

:backend_ok
echo Backend OK (http://localhost:3000)

REM ---- 2) JDK ----
if defined JAVA_HOME if exist "%JAVA_HOME%\bin\java.exe" goto :java_ok
if exist "%USERPROFILE%\.gradle\jdks\eclipse_adoptium-17-amd64-windows.2\bin\java.exe" set "JAVA_HOME=%USERPROFILE%\.gradle\jdks\eclipse_adoptium-17-amd64-windows.2"
if exist "%JAVA_HOME%\bin\java.exe" goto :java_ok
if exist "C:\Program Files\Eclipse Adoptium\jdk-21.0.13.10002-hotspot\bin\java.exe" set "JAVA_HOME=C:\Program Files\Eclipse Adoptium\jdk-21.0.13.10002-hotspot"
if not exist "%JAVA_HOME%\bin\java.exe" (
    echo Khong tim thay JDK 17/21. Cai JDK 17 roi chay lai.
    pause
    exit /b 1
)
:java_ok
echo JAVA_HOME=%JAVA_HOME%

REM ---- 3) Mo game ----
call "%CLIENT%\gradlew.bat" :lwjgl3:run --offline
if not errorlevel 1 goto :done
echo Offline run that bai, thu lai online...
call "%CLIENT%\gradlew.bat" :lwjgl3:run

:done
echo.
echo Game da dong. Nhan phim bat ky de thoat.
pause >nul
endlocal
