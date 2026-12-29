package com.chuanwen.jiayuektv;

import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.IOException;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;

/** 家悦K歌服务器 HTTP 封装（同步方法，请在子线程调用）。 */
public class Api {

    private static final class Session {
        final String base;
        final String token;

        Session(String base, String token) {
            this.base = base;
            this.token = token;
        }
    }

    private static volatile Session session = new Session("", "");

    public static String base() {
        return session.base;
    }

    public static void useServer(String base, String token) {
        session = new Session(base, token);
    }

    public static String tokenFor(String url) {
        Session current = session;
        return !current.base.isEmpty() && url.startsWith(current.base + "/") ? current.token : "";
    }

    /** 检查服务端并按需验证密码，成功后返回用于后续连接的会话令牌。 */
    public static String verify(String base, String savedToken, String password) throws Exception {
        Session candidate = new Session(base, savedToken);
        HttpResult status = request(candidate, "GET", "/api/access/status", null);
        if (status.code == 404) {
            HttpResult legacy = request(candidate, "GET", "/api/stats", null);
            if (legacy.code == 200 && new JSONObject(legacy.body).has("songCount")) return "";
        }
        if (status.code != 200) throw new IOException("无法连接家悦K歌服务器");
        JSONObject info = new JSONObject(status.body);
        if (!"jiayuektv".equals(info.optString("service"))) throw new IOException("该地址不是家悦K歌服务端");
        if (!info.optBoolean("required")) return "";
        if (password.isEmpty() && info.optBoolean("authorized")) return savedToken;
        if (password.isEmpty()) throw new IOException("请输入服务器访问密码");

        JSONObject credentials = new JSONObject();
        credentials.put("password", password);
        credentials.put("client", "android");
        HttpResult login = request(new Session(base, ""), "POST", "/api/access/login", credentials);
        if (login.code == 401) throw new IOException("服务器访问密码错误，请重试");
        if (login.code == 429) throw new IOException("密码尝试次数过多，请稍后再试");
        if (login.code != 200) throw new IOException("无法验证服务器访问密码");
        return new JSONObject(login.body).optString("token", "");
    }

    static boolean isServer(String base) throws Exception {
        Session target = new Session(base, "");
        HttpResult status = request(target, "GET", "/api/access/status", null, 700);
        if (status.code == 404) {
            HttpResult legacy = request(target, "GET", "/api/stats", null, 700);
            return legacy.code == 200 && new JSONObject(legacy.body).has("songCount");
        }
        return status.code == 200 && "jiayuektv".equals(new JSONObject(status.body).optString("service"));
    }

    public static class HttpResult {
        public int code;
        public String body;
    }

    /** GET 请求，返回原始文本。 */
    public static HttpResult get(String path) throws Exception {
        return request("GET", path, null);
    }

    /** POST 请求（JSON body 可选）。 */
    public static HttpResult post(String path, JSONObject body) throws Exception {
        return request("POST", path, body);
    }

    /** PUT 请求（JSON body 可选）。 */
    public static HttpResult put(String path, JSONObject body) throws Exception {
        return request("PUT", path, body);
    }

    /** DELETE 请求。 */
    public static HttpResult delete(String path) throws Exception {
        return request("DELETE", path, null);
    }

    private static HttpResult request(String method, String path, JSONObject body) throws Exception {
        return request(session, method, path, body);
    }

    private static HttpResult request(Session current, String method, String path, JSONObject body) throws Exception {
        return request(current, method, path, body, 0);
    }

    private static HttpResult request(Session current, String method, String path, JSONObject body, int timeout) throws Exception {
        URL u = new URL(current.base + path);
        HttpURLConnection c = (HttpURLConnection) u.openConnection();
        c.setConnectTimeout(timeout > 0 ? timeout : 5000);
        c.setReadTimeout(timeout > 0 ? timeout : 15000);
        try {
            return exchange(c, current.token, method, body);
        } finally {
            c.disconnect();
        }
    }

    private static HttpResult exchange(HttpURLConnection c, String token, String method, JSONObject body) throws Exception {
        c.setRequestMethod(method);
        c.setInstanceFollowRedirects(false);
        c.setRequestProperty("Accept", "application/json");
        if (!token.isEmpty()) c.setRequestProperty("Authorization", "Bearer " + token);
        if (body != null) {
            c.setDoOutput(true);
            c.setRequestProperty("Content-Type", "application/json");
            byte[] b = body.toString().getBytes(StandardCharsets.UTF_8);
            try (OutputStream os = c.getOutputStream()) {
                os.write(b);
            }
        }
        int code = c.getResponseCode();
        InputStream is = code >= 300 ? c.getErrorStream() : c.getInputStream();
        StringBuilder sb = new StringBuilder();
        if (is != null) {
            try (BufferedReader r = new BufferedReader(new InputStreamReader(is, StandardCharsets.UTF_8))) {
                String line;
                while ((line = r.readLine()) != null) {
                    sb.append(line);
                }
            }
        }
        HttpResult r = new HttpResult();
        r.code = code;
        r.body = sb.toString();
        return r;
    }
}
