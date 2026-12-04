//go:build windows

package rag

const ocrScript = `
$ErrorActionPreference = 'Stop'
[Console]::InputEncoding = New-Object System.Text.UTF8Encoding($false)
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$null = [Windows.Media.Ocr.OcrEngine,Windows.Foundation,ContentType=WindowsRuntime]
$null = [Windows.Media.Ocr.OcrResult,Windows.Foundation,ContentType=WindowsRuntime]
$null = [Windows.Graphics.Imaging.BitmapDecoder,Windows.Foundation,ContentType=WindowsRuntime]
$null = [Windows.Graphics.Imaging.SoftwareBitmap,Windows.Foundation,ContentType=WindowsRuntime]
$null = [Windows.Storage.Streams.InMemoryRandomAccessStream,Windows.Foundation,ContentType=WindowsRuntime]
$null = [Windows.Storage.Streams.DataWriter,Windows.Foundation,ContentType=WindowsRuntime]
$null = [Windows.Globalization.Language,Windows.Foundation,ContentType=WindowsRuntime]
$pdf = $true
try {
    $null = [Windows.Data.Pdf.PdfDocument,Windows.Foundation,ContentType=WindowsRuntime]
    $null = [Windows.Data.Pdf.PdfPageRenderOptions,Windows.Foundation,ContentType=WindowsRuntime]
} catch { $pdf = $false }
$extensions = [System.WindowsRuntimeSystemExtensions].GetMethods()
$asTask = $extensions | Where-Object {
    $_.Name -eq 'AsTask' -and $_.IsGenericMethod -and $_.GetGenericArguments().Length -eq 1 -and
    $_.GetParameters().Length -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq ('IAsyncOperation' + [char]96 + '1')
} | Select-Object -First 1
$asAction = $extensions | Where-Object {
    $_.Name -eq 'AsTask' -and -not $_.IsGenericMethod -and $_.GetParameters().Length -eq 1 -and
    $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncAction'
} | Select-Object -First 1

function Wait-Result($operation, [Type]$type) {
    $task = $asTask.MakeGenericMethod($type).Invoke($null, @($operation))
    $task.Wait()
    return $task.Result
}
function Read-Image($stream, $engine) {
    $decoder = Wait-Result ([Windows.Graphics.Imaging.BitmapDecoder]::CreateAsync($stream)) ([Windows.Graphics.Imaging.BitmapDecoder])
    $bitmap = Wait-Result ($decoder.GetSoftwareBitmapAsync()) ([Windows.Graphics.Imaging.SoftwareBitmap])
    try {
        $result = Wait-Result ($engine.RecognizeAsync($bitmap)) ([Windows.Media.Ocr.OcrResult])
        return $result.Text
    } finally {
        $bitmap.Dispose()
    }
}
function Get-Engine($language) {
    if ($language -eq 'auto' -or -not $language) {
        return [Windows.Media.Ocr.OcrEngine]::TryCreateFromUserProfileLanguages()
    }
    $languageObject = [Windows.Globalization.Language]::new($language)
    return [Windows.Media.Ocr.OcrEngine]::TryCreateFromLanguage($languageObject)
}
$engines = @{}
while ($null -ne ($line = [Console]::ReadLine())) {
    $response = @{ reqId = 0; ok = $false }
    try {
        $request = ConvertFrom-Json -InputObject $line
        $response.reqId = $request.reqId
        if (-not $engines.ContainsKey($request.language)) {
            $engines[$request.language] = Get-Engine $request.language
        }
        $engine = $engines[$request.language]
        if ($null -eq $engine) { throw 'OCR language is unavailable' }
        $maxDim = [Windows.Media.Ocr.OcrEngine]::MaxImageDimension
        switch ($request.op) {
            'probe' {
                $response.maxImageDimension = $maxDim
                $response.pdf = $pdf
            }
            'ocr_image' {
                $image = [Convert]::FromBase64String(($request.image -split ',', 2)[1])
                $stream = [Windows.Storage.Streams.InMemoryRandomAccessStream]::new()
                $writer = [Windows.Storage.Streams.DataWriter]::new($stream.GetOutputStreamAt(0))
                try {
                    $writer.WriteBytes($image)
                    $null = Wait-Result ($writer.StoreAsync()) ([uint32])
                    $null = Wait-Result ($writer.FlushAsync()) ([bool])
                    $stream.Seek(0)
                    $response.text = Read-Image $stream $engine
                } finally {
                    $writer.Dispose()
                    $stream.Dispose()
                }
            }
            'ocr_pdf' {
                if (-not $pdf) { throw 'PDF rendering is unavailable' }
                $pdfBytes = [Convert]::FromBase64String($request.pdf)
                $pdfStream = [Windows.Storage.Streams.InMemoryRandomAccessStream]::new()
                $pdfWriter = [Windows.Storage.Streams.DataWriter]::new($pdfStream.GetOutputStreamAt(0))
                try {
                    $pdfWriter.WriteBytes($pdfBytes)
                    $null = Wait-Result ($pdfWriter.StoreAsync()) ([uint32])
                    $null = Wait-Result ($pdfWriter.FlushAsync()) ([bool])
                    $pdfStream.Seek(0)
                    $doc = Wait-Result ([Windows.Data.Pdf.PdfDocument]::LoadFromStreamAsync($pdfStream)) ([Windows.Data.Pdf.PdfDocument])
                    $output = New-Object System.Text.StringBuilder
                    $pages = [Math]::Min([int]$doc.PageCount, [Math]::Min(120, [int]$request.maxPages))
                    for ($i = 0; $i -lt $pages; $i++) {
                        $page = $doc.GetPage([uint32]$i)
                        $stream = [Windows.Storage.Streams.InMemoryRandomAccessStream]::new()
                        try {
                            $options = [Windows.Data.Pdf.PdfPageRenderOptions]::new()
                            $scale = [Math]::Min(2.0, [Math]::Min(3200, $maxDim) / [Math]::Max($page.Size.Width, $page.Size.Height))
                            $options.DestinationWidth = [uint32][Math]::Max(1, [Math]::Floor($page.Size.Width * $scale))
                            $options.DestinationHeight = [uint32][Math]::Max(1, [Math]::Floor($page.Size.Height * $scale))
                            $asAction.Invoke($null, @($page.RenderToStreamAsync($stream, $options))).Wait()
                            $stream.Seek(0)
                            $null = $output.AppendLine((Read-Image $stream $engine))
                        } finally {
                            $stream.Dispose()
                            $page.Dispose()
                        }
                    }
                    $response.text = $output.ToString()
                    if ([System.Text.Encoding]::UTF8.GetByteCount($response.text) -gt 20MB) { throw 'OCR text limit exceeded' }
                } finally {
                    $pdfWriter.Dispose()
                    $pdfStream.Dispose()
                }
            }
            default { throw 'Unknown OCR operation' }
        }
        $response.ok = $true
    } catch {
        $response.Remove('text')
    }
    [Console]::WriteLine((ConvertTo-Json -InputObject $response -Compress))
}
`
