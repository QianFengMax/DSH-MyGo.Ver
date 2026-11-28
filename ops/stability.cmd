@echo off
rem Run the shell stability loop: 3 cold starts with sidebar/rightbar interactions.
rem Usage: ops\stability.cmd
setlocal
set ROOT=%~dp0..
node "%ROOT%\scripts\test-shell-stability.mjs"
exit /b %ERRORLEVEL%