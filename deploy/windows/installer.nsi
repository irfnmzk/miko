Unicode true
ManifestDPIAware true
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "WinVer.nsh"
!include "x64.nsh"
!include "FileFunc.nsh"

!define PRODUCT_EXECUTABLE "miko.exe"
!define PRODUCT_ICON "miko.ico"
!define INSTALL_NOTE "installed-by"
!define START_MENU_SHORTCUT "$SMPROGRAMS\miko.lnk"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\miko"
!define WEBVIEW2_CLIENT "{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"

Name "miko"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\miko"
ShowInstDetails show
ShowUninstDetails show

VIProductVersion "${VERSION}.0"
VIFileVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "miko"
VIAddVersionKey "CompanyName" "miko"
VIAddVersionKey "FileDescription" "miko setup"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "miko"

!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXECUTABLE}"
!define MUI_FINISHPAGE_RUN_TEXT "Open miko"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Function .onInit
    ${IfNot} ${AtLeastWin10}
    ${OrIfNot} ${IsNativeAMD64}
        IfSilent +2
        MessageBox MB_OK|MB_ICONSTOP "miko needs 64-bit Windows 10 or later."
        SetErrorLevel 64
        Quit
    ${EndIf}
FunctionEnd

Function WebView2Installed
    SetRegView 64
    ReadRegStr $0 HKLM "SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\${WEBVIEW2_CLIENT}" "pv"
    ${If} $0 != ""
    ${AndIf} $0 != "0.0.0.0"
        Push 1
        Return
    ${EndIf}
    ReadRegStr $0 HKCU "Software\Microsoft\EdgeUpdate\Clients\${WEBVIEW2_CLIENT}" "pv"
    ${If} $0 != ""
    ${AndIf} $0 != "0.0.0.0"
        Push 1
        Return
    ${EndIf}
    Push 0
FunctionEnd

Function InstallWebView2
    Call WebView2Installed
    Pop $0
    ${If} $0 == 1
        Return
    ${EndIf}
    DetailPrint "Installing the WebView2 runtime"
    InitPluginsDir
    File "/oname=$PLUGINSDIR\MicrosoftEdgeWebview2Setup.exe" "${WEBVIEW2_SETUP}"
    ExecWait '"$PLUGINSDIR\MicrosoftEdgeWebview2Setup.exe" /silent /install' $1
    ${If} $1 != 0
        DetailPrint "WebView2 setup ended with code $1"
    ${EndIf}
FunctionEnd

Function MoveRunningProgramAside
    Delete "$INSTDIR\${PRODUCT_EXECUTABLE}.old"
    ${If} ${FileExists} "$INSTDIR\${PRODUCT_EXECUTABLE}"
        Rename "$INSTDIR\${PRODUCT_EXECUTABLE}" "$INSTDIR\${PRODUCT_EXECUTABLE}.old"
    ${EndIf}
FunctionEnd

Function WriteInstallNote
    FileOpen $0 "$INSTDIR\${INSTALL_NOTE}" w
    FileWrite $0 "setup"
    FileClose $0
FunctionEnd

Function WriteUninstallEntry
    WriteUninstaller "$INSTDIR\uninstall.exe"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "miko"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "Publisher" "miko"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\${PRODUCT_ICON}"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
    WriteRegStr HKCU "${UNINSTALL_KEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
    WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
    WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
    ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
    IntFmt $0 "0x%08X" $0
    WriteRegDWORD HKCU "${UNINSTALL_KEY}" "EstimatedSize" "$0"
FunctionEnd

Section "miko"
    SetShellVarContext current
    Call InstallWebView2
    SetOutPath "$INSTDIR"
    Call MoveRunningProgramAside
    File "/oname=${PRODUCT_EXECUTABLE}" "${BINARY}"
    File "/oname=${PRODUCT_ICON}" "${ICON}"
    Call WriteInstallNote
    CreateShortcut "${START_MENU_SHORTCUT}" "$INSTDIR\${PRODUCT_EXECUTABLE}" "" "$INSTDIR\${PRODUCT_ICON}"
    Call WriteUninstallEntry
SectionEnd

Function un.StopIfMikoIsRunning
    ClearErrors
    Delete "$INSTDIR\${PRODUCT_EXECUTABLE}"
    ${IfNot} ${Errors}
        Return
    ${EndIf}
    IfSilent +2
    MessageBox MB_OK|MB_ICONEXCLAMATION "miko is still open. Close it, then uninstall again."
    SetErrorLevel 2
    Quit
FunctionEnd

Section "Uninstall"
    SetShellVarContext current
    Call un.StopIfMikoIsRunning
    Delete "$INSTDIR\${PRODUCT_EXECUTABLE}.old"
    Delete "$INSTDIR\${PRODUCT_EXECUTABLE}.new"
    Delete "$INSTDIR\${PRODUCT_ICON}"
    Delete "$INSTDIR\${INSTALL_NOTE}"
    Delete "$INSTDIR\uninstall.exe"
    RMDir "$INSTDIR"
    Delete "${START_MENU_SHORTCUT}"
    DeleteRegKey HKCU "${UNINSTALL_KEY}"
SectionEnd
