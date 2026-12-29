set -euo pipefail
tools="$(ls -d "$ANDROID_HOME"/build-tools/* | sort -V | tail -1)"
android="$ANDROID_HOME/platforms/android-35/android.jar"
mkdir -p injected dex
javac --release 8 -cp "$android" -d injected /patch/AccessPatch.java
"$tools/d8" --min-api 23 --lib "$android" --output dex $(find injected -name '*.class' -type f)
python3 /patch/repack.py jiayuektv-1.1.7.apk dex-rebuilt.apk dex/classes.dex unsigned.apk
"$tools/zipalign" -f -P 16 4 unsigned.apk aligned.apk
"$tools/apksigner" sign --ks /sign/debug.keystore --ks-key-alias androiddebugkey --ks-pass pass:android --key-pass pass:android --out jiayuektv-1.1.7-access.apk aligned.apk
"$tools/apksigner" verify --print-certs jiayuektv-1.1.7-access.apk
for apk in jiayuektv-1.1.7.apk jiayuektv-1.1.7-access.apk; do
    "$tools/aapt" dump badging "$apk" | grep -E "^(package:|application-label:|sdkVersion:|native-code:)"
done