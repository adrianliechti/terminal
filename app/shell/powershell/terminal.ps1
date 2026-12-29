# Tells Terminal about the directory, the prompts and the commands.
if ($Global:__TerminalPrompt) { return }
$Global:__TerminalPrompt = $function:prompt
$Global:__TerminalHistory = -1

function Global:prompt {
  $ok = $?
  $code = $Global:LASTEXITCODE
  $e = [char]27
  $last = Get-History -Count 1
  $text = ''
  if ($last -and $last.Id -ne $Global:__TerminalHistory) {
    $result = if ($ok) { 0 } elseif ($code) { $code } else { 1 }
    $text += "$e]133;D;$result$e\"
    $Global:__TerminalHistory = $last.Id
  }
  $dir = $executionContext.SessionState.Path.CurrentLocation
  if ($dir.Provider.Name -eq 'FileSystem') { $text += "$e]9;9;`"$($dir.ProviderPath)`"$e\" }
  $text += "$e]133;A$e\"
  $text += (& $Global:__TerminalPrompt) -join ''
  $text += "$e]133;B$e\"
  $Global:LASTEXITCODE = $code
  $text
}
