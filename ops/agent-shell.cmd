@echo off
chcp 65001 >nul
rem Peer coordination helper; see ops\blocks.md.
powershell.exe -NoProfile -ExecutionPolicy Bypass -NoExit -Command ". '%~dp0go-env.ps1'"
