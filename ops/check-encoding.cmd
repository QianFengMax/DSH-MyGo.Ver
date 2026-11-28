@echo off
chcp 65001 >nul
rem Encoding guard: refuses mojibake / BOM / non-UTF-8 source files.
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0check-encoding.ps1" %*
