if (-not (Test-Path Variable:global:SingularityOriginalPrompt)) {
    $global:SingularityOriginalPrompt = $function:prompt
    function global:prompt {
        $previousExit = $global:LASTEXITCODE
        $context = & singularity shell prompt 2>$null
        $global:LASTEXITCODE = $previousExit
        if (!$context) { return (& $global:SingularityOriginalPrompt) }
        Write-Host "$([Environment]::UserName)@$([Environment]::MachineName) " -ForegroundColor Green -NoNewline
        Write-Host "$($executionContext.SessionState.Path.CurrentLocation) " -ForegroundColor Yellow -NoNewline
        Write-Host $context -ForegroundColor Magenta
        return '$ '
    }
}