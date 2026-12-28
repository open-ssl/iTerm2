; iTerm2 installer (NSIS). Built by scripts/windows-package.sh:
;   makensis -DVERSION=x.y.z -DSRCDIR=<dir with iTerm2.exe> -DOUTFILE=<out> installer.nsi
Unicode true
!include "MUI2.nsh"
!include "LogicLib.nsh"

!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!ifndef SRCDIR
  !define SRCDIR "..\..\dist-windows"
!endif
!ifndef OUTFILE
  !define OUTFILE "iTerm2-Setup.exe"
!endif

Name "iTerm2"
OutFile "${OUTFILE}"
InstallDir "$LOCALAPPDATA\Programs\iTerm2"
InstallDirRegKey HKCU "Software\iTerm2" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma

!define MUI_ICON "icon.ico"
!define MUI_UNICON "icon.ico"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\iTerm2.exe"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Function EnsureWebView2
  ; The Evergreen runtime registers this key (machine 32-bit view or per-user).
  ReadRegStr $0 HKLM "SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
  ${If} $0 == ""
    ReadRegStr $0 HKCU "Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
  ${EndIf}
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    DetailPrint "Installing the Microsoft WebView2 runtime..."
    NSISdl::download "https://go.microsoft.com/fwlink/p/?LinkId=2124703" "$TEMP\MicrosoftEdgeWebview2Setup.exe"
    Pop $1
    ${If} $1 == "success"
      ExecWait '"$TEMP\MicrosoftEdgeWebview2Setup.exe" /silent /install' $2
      Delete "$TEMP\MicrosoftEdgeWebview2Setup.exe"
    ${Else}
      MessageBox MB_ICONEXCLAMATION|MB_OK "Could not download the WebView2 runtime ($1). Install it from https://developer.microsoft.com/microsoft-edge/webview2/ and start iTerm2 again."
    ${EndIf}
  ${EndIf}
FunctionEnd

Section "Install"
  SetOutPath "$INSTDIR"
  File "${SRCDIR}\iTerm2.exe"
  File "icon.ico"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  Call EnsureWebView2
  CreateDirectory "$SMPROGRAMS\iTerm2"
  CreateShortcut "$SMPROGRAMS\iTerm2\iTerm2.lnk" "$INSTDIR\iTerm2.exe" "" "$INSTDIR\icon.ico"
  CreateShortcut "$SMPROGRAMS\iTerm2\Uninstall iTerm2.lnk" "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\iTerm2" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\iTerm2" "DisplayName" "iTerm2"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\iTerm2" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\iTerm2" "DisplayIcon" "$INSTDIR\icon.ico"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\iTerm2" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\iTerm2" "NoModify" 1
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\iTerm2.exe"
  Delete "$INSTDIR\icon.ico"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\iTerm2\iTerm2.lnk"
  Delete "$SMPROGRAMS\iTerm2\Uninstall iTerm2.lnk"
  RMDir "$SMPROGRAMS\iTerm2"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\iTerm2"
  DeleteRegKey HKCU "Software\iTerm2"
SectionEnd
