package ram.ka.ru;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import org.openjdk.jmh.annotations.*;

import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.Arrays;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicInteger;

@State(Scope.Benchmark)
@BenchmarkMode(Mode.AverageTime)
@OutputTimeUnit(TimeUnit.MICROSECONDS)
@Warmup(iterations = 5, time = 1)
@Measurement(iterations = 10, time = 1)
@Fork(3)
@Threads(1)
public class JMHHttpBenchmark {
    @Param({"JSON", "XML", "Protobuf", "FlatBuffers"})
    public String format;

    @Param({"false", "true"})
    public boolean encodePerRequest;

    private HttpServer server;
    private HttpClient client;
    private HttpRequest request;
    private final AtomicInteger next = new AtomicInteger();
    private int payloadSize;

    @Setup
    public void setup() throws Exception {
        BenchmarkCodec codec = new BenchmarkCodec(format);
        payloadSize = codec.payload(0).length;
        server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
        server.createContext("/user", exchange -> serve(exchange, codec));
        server.start();
        try {
            client = HttpClient.newBuilder()
                    .version(HttpClient.Version.HTTP_1_1)
                    .connectTimeout(Duration.ofSeconds(5))
                    .build();
            request = HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + server.getAddress().getPort() + "/user"))
                    .timeout(Duration.ofSeconds(5))
                    .GET()
                    .build();
            for (int i = 0; i < 2; i++) {
                var response = client.send(request, HttpResponse.BodyHandlers.ofByteArray());
                if (response.statusCode() != 200 || !Arrays.equals(response.body(), codec.payload(i))) {
                    throw new IllegalStateException("Unexpected HTTP response for record " + i);
                }
            }
        } catch (Exception e) {
            tearDown();
            throw e;
        }
    }

    private void serve(HttpExchange exchange, BenchmarkCodec codec) throws IOException {
        try (exchange) {
            byte[] body;
            try {
                int index = next.getAndIncrement() & (BenchmarkCodec.CORPUS_SIZE - 1);
                body = encodePerRequest ? codec.encode(index) : codec.payload(index);
            } catch (Exception e) {
                exchange.sendResponseHeaders(500, -1);
                return;
            }
            exchange.getResponseHeaders().set("Cache-Control", "no-store");
            exchange.getResponseHeaders().set("Content-Type", "application/octet-stream");
            exchange.sendResponseHeaders(200, body.length);
            exchange.getResponseBody().write(body);
        }
    }

    @Benchmark
    public int getUser() throws IOException, InterruptedException {
        var response = client.send(request, HttpResponse.BodyHandlers.discarding());
        int status = response.statusCode();
        if (status != 200 || response.headers().firstValueAsLong("Content-Length").orElse(-1) != payloadSize) {
            throw new IllegalStateException("Unexpected HTTP response: " + status);
        }
        return status;
    }

    @TearDown
    public void tearDown() {
        server.stop(0);
        if (client != null) {
            client.close();
        }
    }
}
