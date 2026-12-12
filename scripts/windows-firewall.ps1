# SPDX-License-Identifier: GPL-3.0-or-later

<#
.SYNOPSIS
Sets up the Windows Defender Firewall rule that lets decks reach vynull.exe.

.DESCRIPTION
Lists the rules that concern vynull.exe, offers to delete the ones that block it
or that an earlier run made, and offers to add one inbound allow rule for the
program from the local subnet. Nothing changes without a "y". Run it in an
administrator PowerShell.

.PARAMETER Path
Path of vynull.exe. Asked for when it is left out and there is no vynull.exe in
the current directory.

.EXAMPLE
powershell -ExecutionPolicy Bypass -File .\scripts\windows-firewall.ps1
#>
param([string]$Path)

$ErrorActionPreference = 'Stop'
$ruleName = 'Vynull'

function Confirm-Step([string]$question) {
    return (Read-Host "$question [y/N]") -match '^\s*y(es)?\s*$'
}

function Show-Rules($rules) {
    $rules | ForEach-Object {
        $program = ($_ | Get-NetFirewallApplicationFilter).Program
        '  {0}: {1} {2}, enabled {3}, profile {4}, {5}' -f `
            $_.DisplayName, $_.Direction, $_.Action, $_.Enabled, $_.Profile, $program
    } | Write-Host
}

if (-not $Path) {
    if (Test-Path -LiteralPath '.\vynull.exe') {
        $Path = '.\vynull.exe'
    } else {
        $Path = (Read-Host 'Path of vynull.exe').Trim().Trim('"')
    }
}
if (-not $Path -or -not (Test-Path -LiteralPath $Path -PathType Leaf)) {
    Write-Host "No file at '$Path'. Build vynull.exe first, or pass its path with -Path."
    exit 1
}
# A rule holds the full path of the program.
$exe = (Resolve-Path -LiteralPath $Path).ProviderPath
Write-Host "Program: $exe"

# Without elevation Windows refuses even to list the rules of a program.
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$admin = ([Security.Principal.WindowsPrincipal]$identity).IsInRole(
    [Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $admin) {
    Write-Host 'This needs an administrator PowerShell. Open one and run this again.'
    exit 1
}

# Rules for this program, whoever made them, and rules an earlier run made for
# a vynull.exe that may since have moved.
$forProgram = @(Get-NetFirewallApplicationFilter |
    Where-Object { [Environment]::ExpandEnvironmentVariables($_.Program) -ieq $exe } |
    Get-NetFirewallRule |
    Where-Object { $_.Direction -eq 'Inbound' })
$named = @(Get-NetFirewallRule -DisplayName $ruleName -ErrorAction SilentlyContinue)
$blocking = @($forProgram | Where-Object { $_.Action -eq 'Block' })
$old = @($forProgram + $named |
    Where-Object { $_.Action -eq 'Allow' } |
    Sort-Object -Property Name -Unique)

if ($blocking) {
    Write-Host "`nThese rules block the program. A block rule wins over an allow rule:"
    Show-Rules $blocking
}
if ($old) {
    Write-Host "`nThese rules already allow it, or are named '$ruleName':"
    Show-Rules $old
}

if ($blocking) {
    if (Confirm-Step "`nDelete the blocking rules?") {
        $blocking | Remove-NetFirewallRule
    } else {
        Write-Host 'Kept. The decks cannot reach the program while a rule blocks it.'
    }
}
if ($old -and (Confirm-Step "`nDelete the allow rules listed above, to replace them?")) {
    $old | Remove-NetFirewallRule
}

Write-Host "`nNew rule '$ruleName': allow inbound, all protocols and ports, all profiles,"
Write-Host "from the local subnet only, for $exe"
if (Confirm-Step 'Add it?') {
    New-NetFirewallRule -DisplayName $ruleName -Direction Inbound -Action Allow `
        -Program $exe -Profile Any -RemoteAddress LocalSubnet | Out-Null
    Write-Host 'Added.'
} else {
    Write-Host 'Not added.'
}
