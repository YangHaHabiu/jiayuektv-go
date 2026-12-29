param(
    [Parameter(Mandatory)]
    [string]$DecodedDirectory
)

$dir=Join-Path (Resolve-Path -LiteralPath $DecodedDirectory).ProviderPath 'smali'
$ErrorActionPreference='Stop'
$utf8=[Text.UTF8Encoding]::new($false)
function Rewrite($rel,$map) {
    $path=Join-Path $dir $rel
    $src=[IO.File]::ReadAllText($path) -replace '\r\n',[Environment]::NewLine
    $src=$src.Replace([Environment]::NewLine,[string][char]10)
    $out=& $map $src
    if ($src -ceq $out) {throw "未命中修改点 $rel"}
    [IO.File]::WriteAllText($path,$out,$utf8)
}
function InsertOnce($source,$marker,$after) {
    $first=$source.IndexOf($marker,[StringComparison]::Ordinal)
    if ($first -lt 0 -or $source.IndexOf($marker,$first+$marker.Length,[StringComparison]::Ordinal) -ge 0) {throw "插入位置不唯一 $marker"}
    $source.Insert($first+$marker.Length,[string][char]10+$after.TrimEnd()+[string][char]10)
}
function SwapBlock($source,$prefix,$firstMarker,$endMarker,$replacement) {
    $offset=$source.IndexOf($prefix,[StringComparison]::Ordinal)
    if ($offset -lt 0) {throw "找不到分支 $prefix"}
    $first=$source.IndexOf($firstMarker,$offset,[StringComparison]::Ordinal)
    if ($first -lt 0) {throw "找不到起点 $firstMarker"}
    $end=$source.IndexOf($endMarker,$first,[StringComparison]::Ordinal)
    if ($end -lt 0) {throw "找不到终点 $endMarker"}
    $source.Substring(0,$first)+$replacement.TrimEnd()+[string][char]10+[string][char]10+$source.Substring($end)
}
Rewrite 'com\chuanwen\jiayuektv\SettingsActivity.smali' {
    param($src)
    $out=InsertOnce $src '    iput-object v7, v0, Lcom/chuanwen/jiayuektv/SettingsActivity;->J:Landroid/widget/EditText;' @'
    invoke-static {v0, v7}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->addPassword(Landroid/app/Activity;Landroid/widget/EditText;)V
'@
    $out=InsertOnce $out '    iput-object v7, v0, Lcom/chuanwen/jiayuektv/SettingsActivity;->L:Landroid/widget/Button;' @'
    invoke-static {v0, v7}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->addEnterButton(Landroid/app/Activity;Landroid/widget/Button;)V
'@
    SwapBlock $out '    const-string v11, "https://"' '    invoke-virtual {v7, v11, v10}, Ljava/lang/String;->replace(Ljava/lang/CharSequence;Ljava/lang/CharSequence;)Ljava/lang/String;' '    .line 244' @'
    invoke-static {v0, v7}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->preserveHttps(Landroid/app/Activity;Ljava/lang/String;)Ljava/lang/String;
    move-result-object v7
'@
}
Rewrite 'com\chuanwen\jiayuektv\MainActivity.smali' {
    param($src)
    $out=InsertOnce $src '    invoke-super {p0, p1}, Lf/h;->onCreate(Landroid/os/Bundle;)V' @'
    invoke-static {p0}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->initialize(Landroid/content/Context;)V
'@
    $old=@'
    if-nez v6, :cond_5

    .line 183
'@
    $new=@'
    invoke-static {}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->consumeSessionChange()Z
    move-result v7
    if-eqz v6, :access_refresh
    if-eqz v7, :cond_5

    :access_refresh
    .line 183
'@
    if (!$out.Contains($old.TrimEnd())) {throw '无法定位官方客户端的连接恢复逻辑'}
    $out.Replace($old.TrimEnd(),$new.TrimEnd())
}
Rewrite 'q1.1\y.smali' {
    param($src)
    $src.Replace('    invoke-virtual {v1, v0}, Ljava/lang/String;->concat(Ljava/lang/String;)Ljava/lang/String;', '    invoke-static {p1, v0}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->candidate(Landroid/app/Activity;Ljava/lang/String;)Ljava/lang/String;')
}
Rewrite 'q1.1\E.smali' {
    param($src)
    $src=InsertOnce $src '    invoke-virtual {v0}, Lcom/chuanwen/jiayuektv/SettingsActivity;->x()V' @'
    invoke-static {v0}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->showEnterButton(Landroid/app/Activity;)V
'@
    $src.Replace('    invoke-virtual {v1, v2}, Landroid/widget/TextView;->setText(Ljava/lang/CharSequence;)V','    invoke-static {v0, v1, v2}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->showFailure(Landroid/app/Activity;Landroid/widget/TextView;Ljava/lang/CharSequence;)V')
}
Rewrite 'C\n.smali' {
    param($src)
    $out=SwapBlock $src '    :pswitch_4' '    :try_start_4' '    iget-object v3, v2, Lcom/chuanwen/jiayuektv/SettingsActivity;->C:Landroid/os/Handler;' @'
    invoke-static {v2, v0}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->verify(Landroid/app/Activity;Ljava/lang/String;)Z
    move-result v10
'@
    $out=SwapBlock $out '    :pswitch_2' '    :try_start_0' '    new-instance v5, Ljava/lang/StringBuilder;' @'
    :try_start_0
    invoke-virtual {v5, v3}, Ljava/lang/String;->concat(Ljava/lang/String;)Ljava/lang/String;
    move-result-object v7
    invoke-virtual {v7, v0}, Ljava/lang/String;->concat(Ljava/lang/String;)Ljava/lang/String;
    move-result-object v7
    invoke-static {v7}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->discover(Ljava/lang/String;)Z
    move-result v5
    if-eqz v5, :cond_9
'@
    $out.Replace('    invoke-virtual {v2}, Ljava/net/HttpURLConnection;->disconnect()V','    nop')
}
Rewrite 'X0\b.smali' {
    param($src)
    $position='    invoke-virtual {v0}, Lt0/d;->g()Lv2/j;'
    $start=$src.IndexOf('.method public a()LI/e;',[StringComparison]::Ordinal)
    if ($start -lt 0) {throw '找不到请求组装函数'}
    $before=$src.IndexOf($position,$start,[StringComparison]::Ordinal)
    if ($before -lt 0 -or $before -ge $src.IndexOf('.end method',$start,[StringComparison]::Ordinal)) {throw '找不到请求头插入位置'}
    $auth=@'
    invoke-virtual {v2}, Lv2/l;->toString()Ljava/lang/String;
    move-result-object v4
    invoke-static {v4}, Lcom/chuanwen/jiayuektv/patch/AccessPatch;->bearer(Ljava/lang/String;)Ljava/lang/String;
    move-result-object v4
    invoke-virtual {v4}, Ljava/lang/String;->isEmpty()Z
    move-result v5
    if-nez v5, :no_session_header
    const-string v5, "Authorization"
    invoke-virtual {v0, v5}, Lt0/d;->i(Ljava/lang/String;)V
    invoke-virtual {v0, v5, v4}, Lt0/d;->f(Ljava/lang/String;Ljava/lang/String;)V
    :no_session_header
'@
    $src.Insert($before,$auth.TrimEnd()+[string][char]10)
}
'已接入原生设置页、验证、发现、启动会话和网络请求'
