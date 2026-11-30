package ram.ka.ru;

import org.openjdk.jmh.annotations.*;

import java.util.concurrent.TimeUnit;

@State(Scope.Thread)
@BenchmarkMode(Mode.AverageTime)
@OutputTimeUnit(TimeUnit.NANOSECONDS)
@Warmup(iterations = 5, time = 1)
@Measurement(iterations = 10, time = 1)
@Fork(3)
@Threads(1)
public class JMHSerializationBenchmark {
    @Param({"JSON", "XML", "Protobuf", "FlatBuffers"})
    public String format;

    private BenchmarkCodec codec;
    private int index;

    @Setup
    public void setup() throws Exception {
        codec = new BenchmarkCodec(format);
    }

    @Benchmark
    public byte[] encode() throws Exception {
        return codec.encode(nextIndex());
    }

    @Benchmark
    public long decodeAndRead() throws Exception {
        return codec.decodeAndRead(codec.payload(nextIndex()));
    }

    @Benchmark
    public long roundTrip() throws Exception {
        return codec.decodeAndRead(codec.encode(nextIndex()));
    }

    private int nextIndex() {
        int current = index;
        index = (index + 1) % BenchmarkCodec.CORPUS_SIZE;
        return current;
    }
}
