$ErrorActionPreference = 'Stop'

$mt = Get-Command mt.exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
if (-not $mt) {
    $sdkBin = Join-Path ${env:ProgramFiles(x86)} 'Windows Kits\10\bin'
    $mt = Get-ChildItem -LiteralPath $sdkBin -Filter mt.exe -File -Recurse -ErrorAction SilentlyContinue |
        Where-Object { $_.Directory.Name -eq 'x64' } |
        Sort-Object FullName -Descending | Select-Object -First 1
}
if (-not $mt) { throw 'Windows SDK mt.exe is required to embed the UAC manifest.' }
$mtPath = if ($mt -is [System.IO.FileInfo]) { $mt.FullName } else { $mt.Source }

$outputRoot = Join-Path $PSScriptRoot 'build'
$output = Join-Path $outputRoot 'windows-amd64'
$stage = Join-Path $outputRoot ('.stage-' + [Guid]::NewGuid().ToString('N'))
$manifest = Join-Path $PSScriptRoot 'app.manifest'

Push-Location -LiteralPath $PSScriptRoot
try {
    go tool mygo build -platform windows/amd64 -skip-installer -o $stage
    if ($LASTEXITCODE -ne 0) { throw 'MyGo build failed.' }

    $executables = @(Get-ChildItem -LiteralPath (Join-Path $stage 'windows-amd64') -Filter '*.exe' -File)
    if ($executables.Count -ne 1) { throw 'Expected exactly one Windows executable.' }
    $exe = $executables[0]
    $resource = "$($exe.FullName);#1"
    & $mtPath -nologo "-inputresource:$resource" -manifest $manifest "-outputresource:$resource"
    if ($LASTEXITCODE -ne 0) { throw 'Embedding the UAC manifest failed.' }

    New-Item -ItemType Directory -Path $output -Force | Out-Null
    $destination = Join-Path $output $exe.Name
    Move-Item -LiteralPath $exe.FullName -Destination $destination -Force
    Write-Host "Built: $destination"
} finally {
    Pop-Location
    if (Test-Path -LiteralPath $stage) {
        Remove-Item -LiteralPath $stage -Recurse -Force
    }
}
