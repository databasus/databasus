Unicode true
RequestExecutionLevel admin
AutoCloseWindow true
Name "Databasus"
OutFile "Databasus-x64.exe"
!define AppIcon "resources\ui\build\favicon.ico"
Icon "app\${AppIcon}"
UninstallIcon "app\${AppIcon}"
UninstallText "Remove Databasus? Your profile and backups will be kept."
UninstPage uninstConfirm
UninstPage instfiles
!include x64.nsh
!include FileFunc.nsh
!define Registration "Software\Microsoft\Windows\CurrentVersion\Uninstall\Databasus"
!define Shortcut "$SMPROGRAMS\Databasus.lnk"

!macro Fail message
  MessageBox MB_ICONSTOP|MB_OK "${message}" /SD IDOK
  SetErrorLevel 1
  Quit
!macroend

!macro CheckPath path
  ${GetFileAttributes} "${path}" "REPARSE_POINT" $1
  StrCmp $1 1 failed
!macroend

!macro CheckInstallation
  SetRegView 64
  SetShellVarContext all
  StrCpy $INSTDIR "$PROGRAMFILES64\Databasus"
  ${IfNot} ${IsNativeAMD64}
    !insertmacro Fail "Databasus requires Windows x64."
  ${EndIf}

  !insertmacro CheckPath "$INSTDIR"
  !insertmacro CheckPath "$INSTDIR\Uninstall.exe"
  !insertmacro CheckPath "$INSTDIR\Databasus.exe"
  ReadRegStr $0 HKLM "${Registration}" "UninstallString"
  StrCpy $2 '"$INSTDIR\Uninstall.exe"'
!macroend

!macro StopRunningDesktop
  nsExec::Exec `"$SYSDIR\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -Command "$$ErrorActionPreference='Stop';$$d=$$env:ProgramW6432+'\Databasus\';function q{@(Get-CimInstance Win32_Process|?{$$_.ProcessId -ne $$PID -and $$_.ExecutablePath -and $$_.ExecutablePath.StartsWith($$d,[StringComparison]::OrdinalIgnoreCase) -and $$_.ExecutablePath -ine ($$d+'Uninstall.exe')})};$$r=q;if(!$$r.Count){exit 0};$$r|?{$$_.ExecutablePath -ieq ($$d+'Databasus.exe')}|%{Stop-Process -Id $$_.ProcessId -Force -EA 0};$$t=(Get-Date).AddSeconds(5);while((q|?{$$_.ExecutablePath -ieq ($$d+'resources\databasus.exe')}) -and (Get-Date) -lt $$t){Start-Sleep -Milliseconds 200};q|%{Stop-Process -Id $$_.ProcessId -Force -EA 0};$$t=(Get-Date).AddSeconds(5);while((q).Count -and (Get-Date) -lt $$t){Start-Sleep -Milliseconds 200};exit [int]((q).Count -gt 0)"`
  Pop $1
  StrCmp $1 0 0 failed
!macroend

Section
  !insertmacro CheckInstallation
  ${GetParameters} $3
  ${If} $0 == $2
    !insertmacro StopRunningDesktop
    ; _?= keeps ExecWait attached to the process which performs removal.
    InitPluginsDir
    CopyFiles /SILENT "$INSTDIR\Uninstall.exe" "$PLUGINSDIR"
    IfErrors failed
    ExecWait '"$PLUGINSDIR\Uninstall.exe" /S _?=$INSTDIR' $0
    IfErrors failed
    StrCmp $0 0 0 failed
    StrCmp $3 "/S /REMOVE" done
  ${EndIf}

  StrCmp $3 "/S /REMOVE" failed
  IfFileExists "${Shortcut}" failed
  System::Call 'advapi32::RegOpenKeyExW(p 0x80000002, w "${Registration}", i 0, i 0x20119, *p .r1) i.r0'
  StrCmp $0 2 0 failed

  ${If} ${FileExists} "$INSTDIR\*.*"
    !insertmacro Fail "Move the remaining files out of the Databasus folder in Program Files and try again."
  ${EndIf}

  ClearErrors
  SetOutPath "$INSTDIR"
  File /r "app\*"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "${Shortcut}" "$INSTDIR\Databasus.exe" "" "$INSTDIR\${AppIcon}" 0
  WriteRegStr HKLM "${Registration}" "DisplayName" "Databasus"
  WriteRegStr HKLM "${Registration}" "DisplayIcon" "$INSTDIR\${AppIcon}"
  WriteRegStr HKLM "${Registration}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${Registration}" "UninstallString" $2
  IfErrors failed done

failed:
  !insertmacro Fail "Quit Databasus and check the installation before trying again."
done:
SectionEnd

Section "Uninstall"
  !insertmacro CheckInstallation
  StrCmp $0 $2 0 failed
  !insertmacro StopRunningDesktop
  ${If} ${FileExists} "${Shortcut}"
    !insertmacro CheckPath "${Shortcut}"
    nsExec::Exec `"$SYSDIR\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -Command "exit [int]((New-Object -ComObject WScript.Shell).CreateShortcut([Environment]::GetFolderPath('CommonPrograms') + '\Databasus.lnk').TargetPath -ne ($$env:ProgramW6432 + '\Databasus\Databasus.exe'))"`
    Pop $0
    StrCmp $0 0 0 failed
  ${EndIf}

  !include remove.nsh
  ClearErrors
  Delete "$INSTDIR\Uninstall.exe"
  Delete "${Shortcut}"
  DeleteRegKey HKLM "${Registration}"
  IfErrors failed
  RMDir "$INSTDIR"
  Return

failed:
  !insertmacro Fail "Quit Databasus and check the installation before trying again."
SectionEnd
