# Runs Blood with the Clang and the Windows libraries it needs, wherever they are installed. Example: scripts\blood.ps1 test
function Find-First([string]$what, [string[]]$places) {
    foreach ($place in $places) {
        $hit = Get-Item $place -ErrorAction Ignore | Sort-Object FullName | Select-Object -Last 1
        if ($hit) { return $hit.FullName }
    }
    [Console]::Error.WriteLine("$what was not found. See guides/HOW_TO_RUN.md, step 1.")
    exit 1
}
$vswhere = "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe"
$visualStudio = if (Test-Path $vswhere) { & $vswhere -all -products '*' -find 'VC\Tools\MSVC\*\lib\x64' } else { @() }
$blood = Find-First 'Blood' @("$env:USERPROFILE\.blood\bin\blood.exe", "$env:LOCALAPPDATA\Programs\Blood\bin\blood.exe")
$clang = Find-First 'Clang' @("$env:USERPROFILE\.blood\llvm\bin\clang.exe", "$env:ProgramFiles\LLVM\bin\clang.exe")
$msvc = Find-First 'The C++ library of the Visual Studio Build Tools' (@($visualStudio) + 'C:\BuildTools\VC\Tools\MSVC\*\lib\x64')
$sdk = Find-First 'The Windows SDK' @("${env:ProgramFiles(x86)}\Windows Kits\10\Lib\*\um\x64")
$env:PATH = "$(Split-Path $blood);$(Split-Path $clang);$env:PATH"
$env:BLOOD_CC = $clang
$env:LIB = "$msvc;$($sdk -replace 'um\\x64$', 'ucrt\x64');$sdk"
& $blood @args
exit $LASTEXITCODE
