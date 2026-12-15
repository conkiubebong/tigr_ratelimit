# Runs every test of tigr_ratelimit with the interpreter. Usage: powershell -File tests/run_tests.ps1 [-Daomai path]
param([string]$Daomai = 'daomai')
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
$failed = 0
foreach ($t in 'test_units', 'test_golden_gcra', 'test_golden_bucket', 'test_lockout') {
    & $Daomai run --path . "tests/$t.tg"
    if ($LASTEXITCODE -ne 0) { Write-Host "FAILED: $t"; $failed++ }
}
if ($failed -gt 0) { exit 1 }
Write-Host 'tigr_ratelimit: all tests passed'

