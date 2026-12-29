# 官方 1.1.7 APK 的访问验证补丁

此目录包含针对[上游 1.1.7 Release](https://github.com/chuanwen168/jiayuektv-go/releases/tag/v1.1.7) 的补丁。它保留原包名、版本及资源，并添加密码框和 HTTP、WebSocket、媒体请求的会话验证。改包需重新签名，同包名的官方版需要先卸载。

在 Windows PowerShell 7 中进入本目录。以下步骤需要 Java、Apktool 2.11.1、Docker，以及本地 Android 调试 keystore。把官方 APK 和 Apktool JAR 放在当前目录后运行。

```powershell
$patch = $PWD.Path
$work = Join-Path $env:TEMP ('jiayuektv-patch-' + [guid]::NewGuid().ToString('N'))
$apk = (Resolve-Path '.\jiayuektv-1.1.7.apk').Path
$apktool = (Resolve-Path '.\apktool.jar').Path
if ((Get-FileHash -LiteralPath $apk).Hash -ne '7158F4E11F193E2C6F1E04613324257A32DEFA60727E749EEDC7A36965FFE40D') {
    throw '官方 APK 的 SHA-256 不匹配'
}
New-Item -ItemType Directory -Path $work | Out-Null
Copy-Item -LiteralPath $apk -Destination $work
java -jar $apktool d -r -o "$work/decoded" $apk
if ($LASTEXITCODE -ne 0) { throw 'APK 解码失败' }
& "$patch/apply.ps1" -DecodedDirectory "$work/decoded"
java -jar $apktool b "$work/decoded" -o "$work/dex-rebuilt.apk"
if ($LASTEXITCODE -ne 0) { throw 'DEX 构建失败' }

$key = (Resolve-Path "$env:USERPROFILE/.android/debug.keystore").Path
docker run --rm --mount "type=bind,source=$work,target=/work" --mount "type=bind,source=$patch,target=/patch,readonly" --mount "type=bind,source=$key,target=/sign/debug.keystore,readonly" --workdir /work ghcr.io/cirruslabs/android-sdk:35 bash -c 'sed "s/\r$//" /patch/build.sh | bash'
```

生成的 `jiayuektv-1.1.7-access.apk` 位于 `$work`。若调试 keystore 存在其他目录，调整 `$key`。
