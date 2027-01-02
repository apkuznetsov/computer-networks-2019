import webcrawler.BridgeCore;

import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;

// Golden oracle: prints the JSON that the JVM half produces for every fixture.
// expected.json (committed) is regenerated with this harness; verify.mjs checks
// the TeaVM browser build against it byte-for-byte.
//
//   javac -d /tmp/golden ../../http-client-web-crawler/src/webcrawler/WebcrawlingParsing.java \
//         src/main/java/webcrawler/BridgeCore.java Golden.java
//   java -cp /tmp/golden Golden fixtures out.json
public class Golden {
    public static void main(String[] args) throws Exception {
        PrintStream out = new PrintStream(args[1], StandardCharsets.UTF_8);
        out.println("[");
        boolean first = true;
        for (Path fixture : Files.list(Path.of(args[0])).sorted().toList()) {
            String html = Files.readString(fixture, StandardCharsets.UTF_8);
            String base = "http://www.ssau.ru/index.html";
            if (!first) {
                out.println(",");
            }
            first = false;
            out.println("  {\"fixture\": \"" + fixture.getFileName() + "\", \"base\": \"" + base
                    + "\", \"out\": " + BridgeCore.parseToJson(base, html) + "}");
        }
        out.println("]");
    }
}
