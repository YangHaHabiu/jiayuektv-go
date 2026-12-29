import re
import sys
from zipfile import ZipFile

original, rebuilt, helper, target = sys.argv[1:]
with ZipFile(original) as stock, ZipFile(rebuilt) as apk, ZipFile(target, 'w', allowZip64=True) as out:
    for item in stock.infolist():
        path = item.filename
        if re.fullmatch(r'META-INF/(?:MANIFEST\.MF|[^/]+\.(?:SF|RSA|DSA|EC))', path, re.I):
            continue
        payload = apk.read(path) if path == 'classes.dex' else stock.read(path)
        out.writestr(item, payload)
    with open(helper, 'rb') as data:
        out.writestr('classes2.dex', data.read(), compress_type=8)
