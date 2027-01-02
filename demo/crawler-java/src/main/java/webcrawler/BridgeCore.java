package webcrawler;

import java.util.LinkedHashSet;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

// Pure bridge logic, shared by the TeaVM export (Bridge) and the JVM golden
// harness (selftest/Golden.java): one HTML page in, a JSON document out.
// title/links come verbatim from WebcrawlingParsing — the lab's own regexes;
// hosts is a simple derivation (scheme://host of every http(s) link) so the
// page can answer the assignment question "which servers does this site link to".
public final class BridgeCore {

  private static final Pattern HOST =
      Pattern.compile("^(?:https?://)([^/]+)", Pattern.CASE_INSENSITIVE);

  public static String parseToJson(final String baseUrl, final String html) {
    final List<String> links = WebcrawlingParsing.parseLinksFromHtmlCode(baseUrl, html);
    final String title = WebcrawlingParsing.parseTitleFromHtmlCode(html);

    final LinkedHashSet<String> hosts = new LinkedHashSet<>();
    for (String link : links) {
      Matcher m = HOST.matcher(link);
      if (m.find()) {
        hosts.add(m.group(1));
      }
    }

    StringBuilder sb = new StringBuilder();
    sb.append('{');
    json(sb, "title", title);
    sb.append(',');
    jsonList(sb, "links", links);
    sb.append(',');
    jsonList(sb, "hosts", new java.util.ArrayList<>(hosts));
    sb.append('}');
    return sb.toString();
  }

  private static void json(StringBuilder sb, String key, String value) {
    sb.append('"').append(key).append("\":\"").append(escape(value)).append('"');
  }

  private static void jsonList(StringBuilder sb, String key, List<String> values) {
    sb.append('"').append(key).append("\":[");
    for (int i = 0; i < values.size(); i++) {
      if (i > 0) {
        sb.append(',');
      }
      sb.append('"').append(escape(values.get(i))).append('"');
    }
    sb.append(']');
  }

  private static String escape(String s) {
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < s.length(); i++) {
      char c = s.charAt(i);
      switch (c) {
        case '"': out.append("\\\""); break;
        case '\\': out.append("\\\\"); break;
        case '\n': out.append("\\n"); break;
        case '\r': out.append("\\r"); break;
        case '\t': out.append("\\t"); break;
        default:
          if (c < 0x20) {
            out.append(String.format("\\u%04x", (int) c));
          } else {
            out.append(c);
          }
      }
    }
    return out.toString();
  }

  private BridgeCore() { }
}
