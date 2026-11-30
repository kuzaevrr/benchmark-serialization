package ram.ka.ru;

import ram.ka.ru.formats.FlatbufFormat;
import ram.ka.ru.formats.JsonFormat;
import ram.ka.ru.formats.ProtobufFormat;
import ram.ka.ru.formats.SerializationFormat;
import ram.ka.ru.formats.XmlFormat;
import ram.ka.ru.model.User;
import ram.ka.ru.model.UserFlatbuf;
import ram.ka.ru.model.UserProto;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.HexFormat;

final class BenchmarkCodec {
    static final int CORPUS_SIZE = 4096;

    private final SerializationFormat format;
    private final Object[] inputs = new Object[CORPUS_SIZE];
    private final byte[][] payloads = new byte[CORPUS_SIZE][];

    BenchmarkCodec(String name) throws Exception {
        format = switch (name) {
            case "JSON" -> new JsonFormat();
            case "XML" -> new XmlFormat();
            case "Protobuf" -> new ProtobufFormat();
            case "FlatBuffers" -> new FlatbufFormat();
            default -> throw new IllegalArgumentException(name);
        };
        MessageDigest digest = MessageDigest.getInstance("SHA-256");
        HexFormat hex = HexFormat.of();
        for (int i = 0; i < CORPUS_SIZE; i++) {
            // Use the same deterministic pseudorandom text in Go and Java.
            String random = hex.formatHex(digest.digest(("benchmark-user:" + i).getBytes(StandardCharsets.US_ASCII)));
            User user = new User(10000L + i, random.substring(0, 16), random.substring(16, 28) + "@example.com",
                    new String[]{random.substring(28, 36), random.substring(36, 44), random.substring(44, 52)});
            inputs[i] = format instanceof ProtobufFormat ? ProtobufFormat.toMessage(user) : user;
            byte[] data = encode(i);
            if (decodeAndRead(data) != readFields(user)) {
                throw new IllegalStateException("Round trip failed for " + name + " at record " + i);
            }
            if (i > 0 && data.length != payloads[0].length) {
                throw new IllegalStateException("Unexpected payload size for " + name + " at record " + i);
            }
            payloads[i] = data;
        }
    }

    byte[] encode(int index) throws Exception {
        return format.serialize(inputs[index]);
    }

    byte[] payload(int index) {
        return payloads[index];
    }

    long decodeAndRead(byte[] data) throws Exception {
        return switch (format.deserialize(data)) {
            case User user -> readFields(user);
            case UserProto.User user -> {
                long value = user.getId() + user.getName().length() + user.getEmail().length();
                for (int i = 0; i < user.getTagsCount(); i++) {
                    value += user.getTags(i).length();
                }
                yield value;
            }
            case UserFlatbuf user -> {
                long value = user.id() + user.name().length() + user.email().length();
                for (int i = 0; i < user.tagsLength(); i++) {
                    value += user.tags(i).length();
                }
                yield value;
            }
            default -> throw new IllegalStateException("Unexpected decoded object");
        };
    }

    private static long readFields(User user) {
        long value = user.getId() + user.getName().length() + user.getEmail().length();
        for (String tag : user.getTags()) {
            value += tag.length();
        }
        return value;
    }
}
