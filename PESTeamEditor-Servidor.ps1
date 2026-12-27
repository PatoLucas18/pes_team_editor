# Servidor local solo para PESTeamEditor.html (compatible con PowerShell 2.0 / Windows 7+). Mismo esquema que EditorOPD.
# No requiere compilar ni instalar nada. Escucha solo en localhost (puertos 8791-8799).
# Solo lee y guarda los archivos que se eligen en el dialogo de Windows, mas los que detecta solo:
# el pes6.exe de la carpeta de arriba (o el que se abra) y, a partir de el, dat\0_text.afs y el Option File de Documentos.
# OJO: PowerShell no distingue mayusculas en los nombres de variables.
$ErrorActionPreference = 'Stop'
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$Html = Join-Path $ScriptDir 'PESTeamEditor.html'
$Es = (Get-UICulture).TwoLetterISOLanguageName -eq 'es'
if (-not (Test-Path $Html)) { Write-Host $(if ($Es) { "No encuentro $Html" } else { "$Html not found" }) -ForegroundColor Red; exit 1 }
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing

$listener = $null
$port = 0
foreach ($tryPort in 8791..8799) {
    try {
        $l = New-Object System.Net.HttpListener
        $l.Prefixes.Add("http://localhost:$tryPort/")
        $l.Start()
        $listener = $l; $port = $tryPort; break
    } catch { }
}
if ($listener -eq $null) { Write-Host $(if ($Es) { 'No se pudo abrir ningun puerto (8791-8799).' } else { 'Could not open any port (8791-8799).' }) -ForegroundColor Red; exit 1 }

$url = "http://localhost:$port/"
Write-Host $(if ($Es) { "PES Team Editor funcionando en $url" } else { "PES Team Editor running at $url" }) -ForegroundColor Green
Write-Host $(if ($Es) { 'Cierra esta ventana (o pulsa Ctrl+C) para detener el servidor.' } else { 'Close this window (or press Ctrl+C) to stop the server.' })
try { Start-Process $url } catch { Write-Host $(if ($Es) { "Abre manualmente: $url" } else { "Open manually: $url" }) }

$script:Allowed = @()      # archivos que el editor puede leer y guardar (rutas completas)

function Send-Bytes($res, $code, $bytes, $ctype) {
    $res.StatusCode = $code
    $res.ContentType = $ctype
    $res.AddHeader('Cache-Control', 'no-store')
    if ($bytes -eq $null) { $bytes = New-Object byte[] 0 }
    $res.ContentLength64 = $bytes.Length
    if ($bytes.Length -gt 0) { $res.OutputStream.Write($bytes, 0, $bytes.Length) }
}

function Send-Text($res, $code, $text) {
    Send-Bytes $res $code ([Text.Encoding]::UTF8.GetBytes([string]$text)) 'text/plain; charset=utf-8'
}

function Get-Param($reqUrl, $name) {
    $q = $reqUrl.Query
    if (-not $q -or $q.Length -lt 2) { return '' }
    foreach ($part in $q.Substring(1).Split('&')) {
        $eq = $part.IndexOf('=')
        if ($eq -lt 0) { continue }
        $k = [Uri]::UnescapeDataString($part.Substring(0, $eq).Replace('+', ' '))
        if ($k -eq $name) { return [Uri]::UnescapeDataString($part.Substring($eq + 1).Replace('+', ' ')) }
    }
    return ''
}

function Test-Local($req, $portNum) {
    $origin = $req.Headers['Origin']
    $site = $req.Headers['Sec-Fetch-Site']
    if ($origin -and $origin -ne "http://localhost:$portNum" -and $origin -ne "http://127.0.0.1:$portNum") { return $false }
    if ($site -and $site -ne 'same-origin' -and $site -ne 'none') { return $false }
    return $true
}

function Get-Norm($anyPath) {
    $full = [IO.Path]::GetFullPath($anyPath)
    if ($full.Length -gt 3) { $full = $full.TrimEnd('\') }
    return $full.ToLower()
}

function Add-Allowed($file) {
    $norm = Get-Norm $file
    if (-not ($script:Allowed -contains $norm)) { $script:Allowed += $norm }
}

function Test-Allowed($anyPath) {
    if (-not $anyPath) { return $false }
    return ($script:Allowed -contains (Get-Norm $anyPath))
}

function Json-Str($s) {
    return '"' + ([string]$s).Replace('\', '\\').Replace('"', '\"') + '"'
}

function New-Owner {
    # ventana invisible siempre encima, para que el dialogo no quede detras del navegador
    $f = New-Object System.Windows.Forms.Form
    $f.TopMost = $true
    $f.ShowInTaskbar = $false
    $f.Opacity = 0
    $f.StartPosition = 'CenterScreen'
    $f.Size = New-Object System.Drawing.Size(1, 1)
    $f.Show()
    $f.Activate()
    return $f
}

function Pick-File($kind, $en) {
    $dlg = New-Object System.Windows.Forms.OpenFileDialog
    if ($kind -eq 'afs') {
        $dlg.Title = if ($en) { 'Open 0_text.afs' } else { 'Abrir 0_text.afs' }
        $dlg.Filter = 'AFS (*.afs)|*.afs'
        $start = Join-Path (Split-Path -Parent $ScriptDir) 'dat'
    } elseif ($kind -eq 'sles') {
        $dlg.Title = if ($en) { 'Open SLES of PES6 (PlayStation 2)' } else { 'Abrir SLES de PES6 (PlayStation 2)' }
        $dlg.Filter = if ($en) { 'PlayStation 2 (SLES*;SLUS*;SLPM*)|SLES*;SLUS*;SLPM*|All files (*.*)|*.*' } else { 'PlayStation 2 (SLES*;SLUS*;SLPM*)|SLES*;SLUS*;SLPM*|Todos los archivos (*.*)|*.*' }
        $start = ''
    } elseif ($kind -eq 'over') {
        $dlg.Title = if ($en) { 'Open OVER.AFS' } else { 'Abrir OVER.AFS' }
        $dlg.Filter = 'AFS (*.afs)|*.afs'
        $start = ''
    } elseif ($kind -eq 'exe') {
        $dlg.Title = if ($en) { 'Open pes6.exe' } else { 'Abrir pes6.exe' }
        $dlg.Filter = if ($en) { 'Executable (*.exe)|*.exe' } else { 'Ejecutable (*.exe)|*.exe' }
        $start = Split-Path -Parent $ScriptDir
    } elseif ($kind -eq 'of2') {
        $dlg.Title = if ($en) { 'Open PCSX2 memory card or PlayStation 2 Option File' } else { 'Abrir memory card de PCSX2 u Option File de PlayStation 2' }
        $dlg.Filter = if ($en) { 'Memory cards and saves (*.ps2;*.psu;*.xps)|*.ps2;*.psu;*.xps|All files (*.*)|*.*' } else { 'Memory card y partidas (*.ps2;*.psu;*.xps)|*.ps2;*.psu;*.xps|Todos los archivos (*.*)|*.*' }
        $start = Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'PCSX2\memcards'
    } else {
        $dlg.Title = if ($en) { 'Open Option File (KONAMI-WIN32PES6OPT)' } else { 'Abrir Option File (KONAMI-WIN32PES6OPT)' }
        $dlg.Filter = if ($en) { 'All files (*.*)|*.*' } else { 'Todos los archivos (*.*)|*.*' }
        $start = Get-SaveDir
    }
    if ($start -and [IO.Directory]::Exists($start)) { $dlg.InitialDirectory = $start }
    $owner = New-Owner
    $picked = ''
    try { if ($dlg.ShowDialog($owner) -eq [System.Windows.Forms.DialogResult]::OK) { $picked = $dlg.FileName } }
    finally { $owner.Close(); $owner.Dispose(); $dlg.Dispose() }
    return $picked
}

function Get-SaveDir {
    $docs = [Environment]::GetFolderPath('MyDocuments')
    if (-not $docs) { return '' }
    return [IO.Path]::Combine($docs, 'KONAMI\Pro Evolution Soccer 6\save\folder1')
}

# nombre guardado dentro del exe (version original de PES6); si no sirve como nombre de archivo, se usa el normal
function Get-ExeName($bytes, $at, $default) {
    if ($bytes.Length -le $at + 64) { return $default }
    $len = 0
    while ($len -lt 64 -and $bytes[$at + $len] -ne 0) { $len++ }
    if ($len -eq 0) { return $default }
    $name = [Text.Encoding]::ASCII.GetString($bytes, $at, $len)
    if ($name.IndexOfAny([IO.Path]::GetInvalidFileNameChars()) -ge 0 -or $name.Contains('\') -or $name.Contains('/') -or $name.StartsWith('.')) { return $default }
    return $name
}

function Find-Option($game, $ofName) {
    $docs = [Environment]::GetFolderPath('MyDocuments')
    if (-not $docs) { return '' }
    $save = [IO.Path]::Combine([IO.Path]::Combine([IO.Path]::Combine($docs, 'KONAMI'), $game), 'save')
    foreach ($n in 1..8) {
        $file = [IO.Path]::Combine([IO.Path]::Combine($save, "folder$n"), $ofName)
        if ([IO.File]::Exists($file)) { return $file }
    }
    return ''
}

# a partir del pes6.exe: el AFS esta en su carpeta dat y el Option File en Documentos
function Find-Related($exeFile) {
    $bytes = [IO.File]::ReadAllBytes($exeFile)
    if ($bytes.Length -gt 4 -and $bytes[0] -eq 0x7F -and $bytes[1] -eq 0x45) {
        # PlayStation 2: los AFS estan junto al SLES o en su carpeta dat
        $here = Split-Path -Parent $exeFile
        $found = @{ afs = ''; over = ''; of = '' }
        foreach ($pair in @(@('afs', '0_TEXT.AFS'), @('over', 'OVER.AFS'))) {
            foreach ($dir in @($here, (Join-Path $here 'dat'))) {
                $file = Join-Path $dir $pair[1]
                if (-not $found[$pair[0]] -and [IO.File]::Exists($file)) { $found[$pair[0]] = $file }
            }
        }
        return $found
    }
    $game = Get-ExeName $bytes 0x77DCD0 'Pro Evolution Soccer 6'
    $afsName = Get-ExeName $bytes 0x77E18C '0_text.afs'
    if (-not $afsName.ToLower().EndsWith('.afs')) { $afsName = '0_text.afs' }
    $ofName = Get-ExeName $bytes 0xA88120 'KONAMI-WIN32PES6OPT'
    if (-not $ofName.StartsWith('KONAMI')) { $ofName = 'KONAMI-WIN32PES6OPT' }
    $dat = [IO.Path]::Combine((Split-Path -Parent $exeFile), 'dat')
    return @{ afs = [IO.Path]::Combine($dat, $afsName); of = (Find-Option $game $ofName) }
}

# autoriza y devuelve las rutas que existen
function Get-RelatedJson($found) {
    $out = @()
    foreach ($key in 'of', 'afs', 'over') {
        $file = $found[$key]
        if ($file -and [IO.File]::Exists($file)) { Add-Allowed $file; $out += ('"' + $key + '":' + (Json-Str $file)) }
    }
    return $out
}

while ($listener.IsListening) {
    $ctx = $null
    try { $ctx = $listener.GetContext() } catch { break }
    $req = $ctx.Request
    $res = $ctx.Response
    try {
        $route = $req.Url.AbsolutePath
        $argPath = Get-Param $req.Url 'p'
        if (-not (Test-Local $req $port)) {
            Send-Text $res 403 'origen no permitido'
        } elseif ($route -eq '/' -or $route -eq '/index.html' -or $route -eq '/PESTeamEditor.html') {
            $pageBytes = [IO.File]::ReadAllBytes($Html)
            Send-Bytes $res 200 $pageBytes 'text/html; charset=utf-8'
        } elseif ($route -eq '/FAQ_en.html') {
            Send-Bytes $res 200 ([IO.File]::ReadAllBytes((Join-Path $ScriptDir 'FAQ_en.html'))) 'text/html; charset=utf-8'
        } elseif ($route -eq '/FAQ.html') {
            Send-Bytes $res 200 ([IO.File]::ReadAllBytes((Join-Path $ScriptDir 'FAQ.html'))) 'text/html; charset=utf-8'
        } elseif ($route -eq '/api/ping') {
            Send-Text $res 200 'pesteameditor'
        } elseif ($route -eq '/api/auto') {
            $exe = Join-Path (Split-Path -Parent $ScriptDir) 'pes6.exe'
            if ([IO.File]::Exists($exe)) { Add-Allowed $exe; $found = Find-Related $exe }
            else { $found = @{ afs = (Join-Path (Split-Path -Parent $ScriptDir) 'dat\0_text.afs'); of = (Find-Option 'Pro Evolution Soccer 6' 'KONAMI-WIN32PES6OPT') } }
            $items = @()
            if ([IO.File]::Exists($exe)) { $items += ('"exe":' + (Json-Str $exe)) }
            $items += Get-RelatedJson $found
            Send-Bytes $res 200 ([Text.Encoding]::UTF8.GetBytes('{' + ($items -join ',') + '}')) 'application/json; charset=utf-8'
        } elseif ($route -eq '/api/pick') {
            if ($req.HttpMethod -ne 'POST') {
                Send-Text $res 405 'metodo no permitido'
            } else {
                $pickKind = Get-Param $req.Url 'kind'
                $dlgKind = $pickKind
                if ($pickKind -eq 'exe' -and (Get-Param $req.Url 'plat') -eq 'ps2') { $dlgKind = 'sles' }
                if ($pickKind -eq 'of' -and (Get-Param $req.Url 'plat') -eq 'ps2') { $dlgKind = 'of2' }
                $chosen = Pick-File $dlgKind ((Get-Param $req.Url 'lang') -eq 'en')
                if ($chosen) {
                    Add-Allowed $chosen
                    $items = @('"path":' + (Json-Str $chosen))
                    if ($pickKind -eq 'exe') { $items += Get-RelatedJson (Find-Related $chosen) }
                    Send-Bytes $res 200 ([Text.Encoding]::UTF8.GetBytes('{' + ($items -join ',') + '}')) 'application/json; charset=utf-8'
                } else { Send-Bytes $res 204 $null 'text/plain; charset=utf-8' }
            }
        } elseif ($route -eq '/api/size' -or $route -eq '/api/range' -or $route -eq '/api/patch') {
            # trozos de archivos grandes (0_text.afs)
            if (-not (Test-Allowed $argPath) -or [IO.Path]::GetExtension($argPath).ToLower() -ne '.afs') {
                Send-Text $res 403 'archivo no permitido'
            } elseif (-not [IO.File]::Exists($argPath)) {
                Send-Text $res 404 'no existe'
            } elseif ($route -eq '/api/size') {
                Send-Text $res 200 ((New-Object IO.FileInfo($argPath)).Length)
            } elseif ($route -eq '/api/range') {
                $off = [long](Get-Param $req.Url 'off')
                $len = [int](Get-Param $req.Url 'len')
                $fs = [IO.File]::Open($argPath, 'Open', 'Read', 'ReadWrite')
                try {
                    $null = $fs.Seek($off, 'Begin')
                    $data = New-Object byte[] $len
                    $done = 0
                    while ($done -lt $len) { $got = $fs.Read($data, $done, $len - $done); if ($got -le 0) { break }; $done += $got }
                } finally { $fs.Close() }
                if ($done -ne $len) { Send-Text $res 416 'fuera del archivo' }
                else { Send-Bytes $res 200 $data 'application/octet-stream' }
            } elseif ($req.HttpMethod -ne 'POST') {
                Send-Text $res 405 'metodo no permitido'
            } else {
                $off = [long](Get-Param $req.Url 'off')
                $ms = New-Object IO.MemoryStream
                $buf = New-Object byte[] 65536
                while (($got = $req.InputStream.Read($buf, 0, $buf.Length)) -gt 0) { $ms.Write($buf, 0, $got) }
                $data = $ms.ToArray()
                if (-not [IO.File]::Exists($argPath + '.editor.bak')) {
                    Write-Host 'Copiando respaldo del AFS (puede tardar)...'
                    [IO.File]::Copy($argPath, $argPath + '.editor.bak')
                }
                $fs = [IO.File]::Open($argPath, 'Open', 'ReadWrite', 'Read')
                try {
                    $null = $fs.Seek($off, 'Begin')
                    $fs.Write($data, 0, $data.Length)
                } finally { $fs.Close() }
                Send-Bytes $res 204 $null 'text/plain; charset=utf-8'
            }
        } elseif ($route -eq '/api/read') {
            if (-not (Test-Allowed $argPath) ) {
                Send-Text $res 403 'archivo no permitido'
            } elseif (-not [IO.File]::Exists($argPath)) {
                Send-Text $res 404 'no existe'
            } else {
                Send-Bytes $res 200 ([IO.File]::ReadAllBytes($argPath)) 'application/octet-stream'
            }
        } elseif ($route -eq '/api/write') {
            if ($req.HttpMethod -ne 'POST') {
                Send-Text $res 405 'metodo no permitido'
            } elseif (-not (Test-Allowed $argPath) ) {
                Send-Text $res 403 'archivo no permitido'
            } else {
                $ms = New-Object IO.MemoryStream
                $buf = New-Object byte[] 65536
                while (($got = $req.InputStream.Read($buf, 0, $buf.Length)) -gt 0) { $ms.Write($buf, 0, $got) }
                $data = $ms.ToArray()
                if ([IO.File]::Exists($argPath) -and -not [IO.File]::Exists($argPath + '.editor.bak')) {
                    [IO.File]::Copy($argPath, $argPath + '.editor.bak')
                }
                if ([IO.File]::Exists($argPath) -and (New-Object IO.FileInfo $argPath).Length -lt 2MB) {
                    [IO.File]::Copy($argPath, $argPath + '.' + (Get-Date -Format 'yyyyMMdd-HHmmss') + '.bak', $true)
                }
                [IO.File]::WriteAllBytes($argPath, $data)
                Send-Bytes $res 204 $null 'text/plain; charset=utf-8'
            }
        } else {
            $res.StatusCode = 404
            $res.ContentLength64 = 0
        }
    } catch {
        Write-Host ("Error en " + $req.Url.AbsolutePath + ": " + $_.Exception.Message) -ForegroundColor Yellow
        try { Send-Text $res 500 $_.Exception.Message } catch { }
    }
    try { $res.OutputStream.Close() } catch { }
}
$listener.Stop()
