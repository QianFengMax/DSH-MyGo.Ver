@echo off
chcp 65001 >nul
rem Peer coordination helper; see ops\blocks.md.
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0build-lock.ps1" %*
