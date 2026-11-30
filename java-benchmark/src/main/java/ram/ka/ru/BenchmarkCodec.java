package ram.ka.ru;

import ram.ka.ru.formats.FlatbufFormat;
import ram.ka.ru.formats.JsonFormat;
import ram.ka.ru.formats.ProtobufFormat;
import ram.ka.ru.formats.SerializationFormat;
import ram.ka.ru.formats.XmlFormat;
import ram.ka.ru.model.User;
import ram.ka.ru.model.UserFlatbuf;
import ram.ka.ru.model.UserProto;

final class BenchmarkCodec {
    private final SerializationFormat format;
    private final Object input;
    private final long expected;

    BenchmarkCodec(String name) {
        User user = User.createTestUser();
        format = switch (name) {
            case "JSON" -> new JsonFormat();
            case "XML" -> new XmlFormat();
            case "Protobuf" -> new ProtobufFormat();
            case "FlatBuffers" -> new FlatbufFormat();
            default -> throw new IllegalArgumentException(name);
        };
        input = format instanceof ProtobufFormat ? ProtobufFormat.toMessage(user) : user;
        expected = readFields(user);
    }

    byte[] encode() throws Exception {
        return format.serialize(input);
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

    byte[] prepare() throws Exception {
        byte[] data = encode();
        if (decodeAndRead(data) != expected) {
            throw new IllegalStateException("Round trip failed for " + format.getFormatName());
        }
        return data;
    }

    private static long readFields(User user) {
        long value = user.getId() + user.getName().length() + user.getEmail().length();
        for (String tag : user.getTags()) {
            value += tag.length();
        }
        return value;
    }
}
