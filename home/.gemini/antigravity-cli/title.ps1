# Format the Antigravity CLI terminal window title from JSON session metadata
# piped to stdin as "<project>: <conversation_title>", deriving the project
# basename from workspace.project_dir -> workspace.current_dir -> cwd, and
# falling back cleanly when either value is absent or JSON is invalid.

$utf8 = New-Object System.Text.UTF8Encoding($false)

function Write-TitleLine {
    param([string]$Text)
    $writer = New-Object System.IO.StreamWriter([Console]::OpenStandardOutput(), $utf8)
    $writer.NewLine = "`n"
    $writer.WriteLine($Text)
    $writer.Flush()
}

function Clean-TitleText {
    param([object]$Value)
    if ($Value -isnot [string]) {
        return ''
    }
    $cleaned = [regex]::Replace($Value, '[\x00-\x1F\x7F]+', ' ')
    $cleaned = [regex]::Replace($cleaned, '\s+', ' ')
    return $cleaned.Trim()
}

function Get-DirName {
    param([object]$Value)
    $cleaned = Clean-TitleText $Value
    if ([string]::IsNullOrEmpty($cleaned)) {
        return ''
    }
    if ($cleaned -match '^[/\\]+$') {
        return '/'
    }
    $trimmed = $cleaned -replace '[/\\]+$', ''
    $parts = $trimmed -split '[/\\]'
    if ($parts.Length -eq 0) {
        return ''
    }
    return $parts[$parts.Length - 1]
}

$reader = New-Object System.IO.StreamReader([Console]::OpenStandardInput(), $utf8)
$raw = $reader.ReadToEnd()
if ([string]::IsNullOrWhiteSpace($raw)) {
    Write-TitleLine 'Antigravity'
    exit 0
}

try {
    $data = $raw | ConvertFrom-Json
} catch {
    Write-TitleLine 'Antigravity'
    exit 0
}

if ($null -eq $data -or ($data -isnot [PSCustomObject] -and $data -isnot [System.Collections.IDictionary])) {
    Write-TitleLine 'Antigravity'
    exit 0
}

$projectCandidates = @()
if ($null -ne $data.workspace -and ($data.workspace -is [PSCustomObject] -or $data.workspace -is [System.Collections.IDictionary])) {
    $projectCandidates += (Get-DirName $data.workspace.project_dir)
    $projectCandidates += (Get-DirName $data.workspace.current_dir)
}
$projectCandidates += (Get-DirName $data.cwd)

$project = ''
foreach ($candidate in $projectCandidates) {
    if (-not [string]::IsNullOrEmpty($candidate)) {
        $project = $candidate
        break
    }
}

$title = Clean-TitleText $data.conversation_title

if (-not [string]::IsNullOrEmpty($project) -and -not [string]::IsNullOrEmpty($title)) {
    if ($project -ceq $title) {
        Write-TitleLine $project
    } else {
        Write-TitleLine "${project}: ${title}"
    }
} elseif (-not [string]::IsNullOrEmpty($title)) {
    Write-TitleLine $title
} elseif (-not [string]::IsNullOrEmpty($project)) {
    Write-TitleLine $project
} else {
    Write-TitleLine 'Antigravity'
}
