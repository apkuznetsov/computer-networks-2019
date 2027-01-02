package webcrawler;

import org.teavm.jso.JSBody;
import org.teavm.jso.JSFunctor;
import org.teavm.jso.JSObject;

// TeaVM entry: publishes globalThis.netlabsJava.parse(base, html) for app.js.
// Everything it returns is computed by BridgeCore on top of the lab's real
// WebcrawlingParsing methods.
public final class Bridge {

  @JSFunctor
  interface ParseFn extends JSObject {
    String parse(String base, String html);
  }

  @JSBody(params = {"fn"},
      script = "globalThis.netlabsJava = { parse: function(base, html) { return fn(base, html); } };")
  private static native void publish(ParseFn fn);

  public static void main(String[] args) {
    publish(new ParseFn() {
      @Override
      public String parse(String base, String html) {
        return BridgeCore.parseToJson(base, html);
      }
    });
  }

  private Bridge() { }
}
