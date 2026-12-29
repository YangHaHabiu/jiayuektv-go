package com.chuanwen.jiayuektv.patch;

import android.app.Activity;
import android.content.Context;
import android.util.AtomicFile;
import android.graphics.drawable.Drawable;
import android.text.InputFilter;
import android.text.InputType;
import android.view.View;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;
import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.lang.ref.WeakReference;
import java.net.CookieHandler;
import java.net.HttpURLConnection;
import java.net.URI;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.WeakHashMap;
import org.json.JSONObject;

public final class AccessPatch {
    private static final Map<Activity, Form> forms = new WeakHashMap<>();
    private static volatile Session session = new Session("", "");
    private static boolean initialized;
    private static boolean reconnect;

    private static final class Session {
        final String base;
        final String token;

        Session(String base, String token) {
            this.base = base;
            this.token = token;
        }
    }

    private static final class Form {
        final WeakReference<EditText> address;
        final WeakReference<EditText> password;
        WeakReference<Button> enter = new WeakReference<>(null);
        volatile String pending = "";
        volatile String error = "";

        Form(EditText address, EditText password) {
            this.address = new WeakReference<>(address);
            this.password = new WeakReference<>(password);
        }
    }

    private static synchronized Form form(Activity activity) {
        return forms.get(activity);
    }

    public static synchronized void initialize(Context context) {
        if (initialized) return;
        initialized = true;
        try {
            byte[] contents = sessionFile(context).readFully();
            if (contents.length <= 1024) {
                JSONObject stored = new JSONObject(new String(contents, StandardCharsets.UTF_8));
                String base = stored.optString("server");
                String token = stored.optString("session_token");
                checkBase(base);
                if (token.matches("[0-9a-f]{64}")) session = new Session(base, token);
            }
        } catch (Exception ignored) {
        }
        CookieHandler.setDefault(new MediaCookies(CookieHandler.getDefault()));
    }

    public static synchronized void addPassword(Activity activity, EditText address) {
        initialize(activity);
        if (forms.containsKey(activity) || !(address.getParent() instanceof LinearLayout)) return;
        LinearLayout parent = (LinearLayout) address.getParent();
        EditText password = new EditText(address.getContext());
        password.setId(View.generateViewId());
        password.setSingleLine(true);
        password.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        password.setFilters(new InputFilter[]{new InputFilter.LengthFilter(256)});
        password.setSaveEnabled(false);
        password.setTextSize(android.util.TypedValue.COMPLEX_UNIT_PX, address.getTextSize());
        password.setTextColor(address.getTextColors());
        password.setHintTextColor(address.getHintTextColors());
        password.setHint("服务器访问密码（启用时填写）");
        Drawable background = address.getBackground();
        if (background != null && background.getConstantState() != null) {
            password.setBackground(background.getConstantState().newDrawable(activity.getResources()).mutate());
        }
        password.setBackgroundTintList(address.getBackgroundTintList());
        password.setPadding(address.getPaddingLeft(), address.getPaddingTop(),
                address.getPaddingRight(), address.getPaddingBottom());
        if (android.os.Build.VERSION.SDK_INT >= 26) {
            password.setImportantForAutofill(View.IMPORTANT_FOR_AUTOFILL_NO);
        }

        LinearLayout.LayoutParams params = new LinearLayout.LayoutParams((LinearLayout.LayoutParams) address.getLayoutParams());
        parent.addView(password, parent.indexOfChild(address) + 1, params);
        int nextDown = address.getNextFocusDownId();
        if (nextDown != View.NO_ID) {
            password.setNextFocusDownId(nextDown);
            View next = activity.findViewById(nextDown);
            if (next != null && next.getNextFocusUpId() == address.getId()) next.setNextFocusUpId(password.getId());
        }
        address.setNextFocusDownId(password.getId());
        password.setNextFocusUpId(address.getId());
        int nextForward = address.getNextFocusForwardId();
        if (nextForward != View.NO_ID) password.setNextFocusForwardId(nextForward);
        address.setNextFocusForwardId(password.getId());
        forms.put(activity, new Form(address, password));
    }

    public static void addEnterButton(Activity activity, Button connect) {
        Form form = form(activity);
        if (form == null || !(connect.getParent() instanceof LinearLayout)) return;
        LinearLayout row = (LinearLayout) connect.getParent();
        Button enter = new Button(connect.getContext());
        enter.setId(View.generateViewId());
        enter.setText("进入主界面");
        enter.setAllCaps(false);
        enter.setTextColor(connect.getTextColors());
        enter.setTextSize(android.util.TypedValue.COMPLEX_UNIT_PX, connect.getTextSize());
        Drawable background = connect.getBackground();
        if (background != null && background.getConstantState() != null) {
            enter.setBackground(background.getConstantState().newDrawable(activity.getResources()).mutate());
        }
        enter.setBackgroundTintList(connect.getBackgroundTintList());
        enter.setPadding(connect.getPaddingLeft(), connect.getPaddingTop(),
                connect.getPaddingRight(), connect.getPaddingBottom());
        enter.setVisibility(View.GONE);
        enter.setOnClickListener(v -> activity.finish());
        LinearLayout.LayoutParams params = new LinearLayout.LayoutParams((LinearLayout.LayoutParams) connect.getLayoutParams());
        params.width = LinearLayout.LayoutParams.WRAP_CONTENT;
        params.weight = 0;
        row.addView(enter, row.indexOfChild(connect) + 1, params);
        enter.setNextFocusLeftId(connect.getId());
        form.enter = new WeakReference<>(enter);
        android.text.TextWatcher hideOnEdit = new android.text.TextWatcher() {
            @Override public void beforeTextChanged(CharSequence s, int start, int count, int after) {}
            @Override public void onTextChanged(CharSequence s, int start, int before, int count) {
                enter.setVisibility(View.GONE);
            }
            @Override public void afterTextChanged(android.text.Editable text) {}
        };
        EditText address = form.address.get();
        if (address != null) address.addTextChangedListener(hideOnEdit);
    }

    public static void showEnterButton(Activity activity) {
        Form form = form(activity);
        Button enter = form == null ? null : form.enter.get();
        if (enter != null) enter.setVisibility(View.VISIBLE);
    }

    public static String candidate(Activity activity, String legacyAddress) {
        Form form = form(activity);
        EditText original = form == null ? null : form.address.get();
        EditText password = form == null ? null : form.password.get();
        if (form != null) {
            form.error = "";
            Button enter = form.enter.get();
            if (enter != null) enter.setVisibility(View.GONE);
            form.pending = password == null ? "" : password.getText().toString();
        }
        if (original != null) {
            String raw = original.getText().toString().trim();
            if (raw.regionMatches(true, 0, "https://", 0, 8)) {
                return "https://" + raw.substring(8).replaceFirst("/+$", "");
            }
        }
        return "http://" + legacyAddress;
    }

    public static String preserveHttps(Activity activity, String displayed) {
        String saved = activity.getSharedPreferences("jiayue_prefs", Context.MODE_PRIVATE).getString("server", "");
        return saved.startsWith("https://") ? saved : displayed;
    }

    public static boolean verify(Activity activity, String base) {
        initialize(activity);
        Form form = form(activity);
        String password = form == null ? "" : form.pending;
        if (form != null) form.pending = "";
        try {
            checkBase(base);
            Session current = session;
            String token = current.base.equals(base) ? current.token : "";
            Result status = request(base + "/api/access/status", null, token, 3000);
            if (status.code == 404 && request(base + "/api/stats", null, "", 3000).code == 200) {
                save(activity, base, "");
                return true;
            }
            if (status.code != 200) return false;
            JSONObject info = new JSONObject(status.body);
            if (!"jiayuektv".equals(info.optString("service"))) return false;
            if (!info.optBoolean("required")) {
                save(activity, base, "");
                return true;
            }
            if (password.isEmpty()) {
                if (!token.isEmpty() && info.optBoolean("authorized")) return true;
                return fail(form, "请输入服务器访问密码");
            }
            JSONObject data = new JSONObject().put("password", password).put("client", "android");
            Result login = request(base + "/api/access/login", data, "", 3000);
            if (login.code == 401) return fail(form, "服务器访问密码错误，请重试");
            if (login.code == 429) return fail(form, "密码尝试次数过多，请稍后重试");
            if (login.code != 200) return fail(form, "无法验证服务器访问密码");
            token = new JSONObject(login.body).optString("token");
            if (!token.matches("[0-9a-f]{64}")) return fail(form, "服务器未返回有效会话");
            save(activity, base, token);
            activity.runOnUiThread(() -> {
                EditText field = form == null ? null : form.password.get();
                if (field != null) field.setText("");
            });
            return true;
        } catch (Exception error) {
            return fail(form, "无法连接服务器，请检查地址和网络");
        }
    }

    public static void showFailure(Activity activity, TextView status, CharSequence fallback) {
        Form form = form(activity);
        status.setText(form != null && !form.error.isEmpty() ? form.error : fallback);
    }

    public static boolean discover(String base) {
        try {
            Result status = request(base + "/api/access/status", null, "", 600);
            if (status.code == 200) {
                return "jiayuektv".equals(new JSONObject(status.body).optString("service"));
            }
            return status.code == 404 && request(base + "/api/stats", null, "", 600).code == 200;
        } catch (Exception ignored) {
            return false;
        }
    }

    public static String bearer(String url) {
        String token = tokenFor(url);
        return token.isEmpty() ? "" : "Bearer " + token;
    }

    private static boolean fail(Form form, String message) {
        if (form != null) form.error = message;
        return false;
    }

    public static synchronized boolean consumeSessionChange() {
        boolean changed = reconnect;
        reconnect = false;
        return changed;
    }

    private static synchronized void save(Context context, String base, String token) {
        reconnect |= !session.base.equals(base) || !session.token.equals(token);
        session = new Session(base, token);
        AtomicFile file = sessionFile(context);
        if (token.isEmpty()) {
            file.delete();
            return;
        }
        FileOutputStream output = null;
        try {
            output = file.startWrite();
            JSONObject data = new JSONObject().put("server", base).put("session_token", token);
            output.write(data.toString().getBytes(StandardCharsets.UTF_8));
            file.finishWrite(output);
        } catch (Exception error) {
            if (output != null) file.failWrite(output);
        }
    }

    private static AtomicFile sessionFile(Context context) {
        return new AtomicFile(new File(context.getNoBackupFilesDir(), "ktv_access.json"));
    }

    private static void checkBase(String base) throws Exception {
        URI uri = new URI(base);
        String path = uri.getRawPath();
        if (uri.getHost() == null || uri.getUserInfo() != null || uri.getRawQuery() != null
                || uri.getRawFragment() != null || uri.getPort() == 0 || uri.getPort() > 65535
                || !("http".equals(uri.getScheme()) || "https".equals(uri.getScheme()))
                || !(path.isEmpty() || "/".equals(path))) throw new IOException("Invalid server");
    }

    private static int port(URI uri) {
        return uri.getPort() != -1 ? uri.getPort() : "https".equalsIgnoreCase(uri.getScheme()) ? 443 : 80;
    }

    private static String tokenFor(String url) {
        Session current = session;
        if (current.token.isEmpty()) return "";
        try {
            URI target = new URI(url);
            URI base = new URI(current.base);
            if (base.getHost() == null || target.getHost() == null
                    || !base.getHost().equalsIgnoreCase(target.getHost())
                    || !base.getScheme().equalsIgnoreCase(target.getScheme()) || port(base) != port(target)) return "";
            String path = target.getPath();
            return path.startsWith("/api/") || path.equals("/ws") || path.startsWith("/hls/")
                    || path.startsWith("/stream/") || path.startsWith("/cover/") ? current.token : "";
        } catch (Exception ignored) {
            return "";
        }
    }

    private static final class MediaCookies extends CookieHandler {
        private final CookieHandler previous;

        MediaCookies(CookieHandler previous) {
            this.previous = previous;
        }

        @Override public Map<String, List<String>> get(URI uri, Map<String, List<String>> headers) throws IOException {
            Map<String, List<String>> original = previous == null ? Collections.emptyMap() : previous.get(uri, headers);
            String token = tokenFor(uri.toString());
            String path = uri.getPath();
            if (token.isEmpty() || path.equals("/ws") || path.startsWith("/api/access/")) return original;
            Map<String, List<String>> updated = new LinkedHashMap<>(original);
            List<String> priorCookies = updated.get("Cookie");
            List<String> cookies = priorCookies == null ? new ArrayList<>() : new ArrayList<>(priorCookies);
            cookies.add("ktv_access_session=" + token);
            updated.put("Cookie", cookies);
            return updated;
        }

        @Override public void put(URI uri, Map<String, List<String>> headers) throws IOException {
            if (previous != null) previous.put(uri, headers);
        }
    }

    private static final class Result {
        final int code;
        final String body;

        Result(int code, String body) {
            this.code = code;
            this.body = body;
        }
    }

    private static Result request(String url, JSONObject data, String token, int timeout) throws Exception {
        HttpURLConnection connection = (HttpURLConnection) new URL(url).openConnection();
        connection.setInstanceFollowRedirects(false);
        connection.setConnectTimeout(timeout);
        connection.setReadTimeout(timeout);
        try {
            if (!token.isEmpty()) connection.setRequestProperty("Authorization", "Bearer " + token);
            if (data != null) {
                connection.setRequestMethod("POST");
                connection.setDoOutput(true);
                connection.setRequestProperty("Content-Type", "application/json; charset=utf-8");
                byte[] body = data.toString().getBytes(StandardCharsets.UTF_8);
                connection.setFixedLengthStreamingMode(body.length);
                try (OutputStream out = connection.getOutputStream()) {
                    out.write(body);
                }
            }
            int code = connection.getResponseCode();
            if (code != 200 || url.endsWith("/api/stats")) return new Result(code, "");
            try (InputStream in = connection.getInputStream(); ByteArrayOutputStream body = new ByteArrayOutputStream()) {
                byte[] buffer = new byte[1024];
                int count;
                while ((count = in.read(buffer)) != -1) {
                    if (body.size() + count > 4096) throw new IOException("Response too large");
                    body.write(buffer, 0, count);
                }
                return new Result(code, new String(body.toByteArray(), StandardCharsets.UTF_8));
            }
        } finally {
            connection.disconnect();
        }
    }
}
