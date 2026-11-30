package main

import (
	"slices"
	"testing"

	"go-benchmark/format"
	"go-benchmark/model"
)

type codecCase struct {
	format.SerializationFormat
	input    any
	read     func([]byte) (int64, error)
	validate func(testing.TB, []byte)
}

func codecCases() []codecCase {
	user := model.NewTestUser()
	proto := &model.UserProto{Id: user.ID, Name: user.Name, Email: user.Email, Tags: user.Tags}

	standard := func(codec format.SerializationFormat) codecCase {
		return codecCase{codec, user, func(data []byte) (int64, error) {
			var decoded model.User
			err := codec.Deserialize(data, &decoded)
			return readFields(decoded.ID, decoded.Name, decoded.Email, decoded.Tags), err
		}, func(t testing.TB, data []byte) {
			var decoded model.User
			if err := codec.Deserialize(data, &decoded); err != nil {
				t.Fatal(err)
			}
			checkUser(t, user, decoded.ID, decoded.Name, decoded.Email, decoded.Tags)
		}}
	}

	protobuf := &format.ProtobufFormat{}
	flatbuffers := &format.FlatbufFormat{}
	return []codecCase{
		standard(&format.JsonFormat{}),
		standard(&format.XmlFormat{}),
		{protobuf, proto, func(data []byte) (int64, error) {
			var decoded model.UserProto
			err := protobuf.Deserialize(data, &decoded)
			return readFields(decoded.Id, decoded.Name, decoded.Email, decoded.Tags), err
		}, func(t testing.TB, data []byte) {
			var decoded model.UserProto
			if err := protobuf.Deserialize(data, &decoded); err != nil {
				t.Fatal(err)
			}
			checkUser(t, user, decoded.Id, decoded.Name, decoded.Email, decoded.Tags)
		}},
		{flatbuffers, user, func(data []byte) (int64, error) {
			var decoded model.UserFlatbuf
			err := flatbuffers.Deserialize(data, &decoded)
			value := decoded.Id() + int64(len(decoded.Name())+len(decoded.Email()))
			for i := 0; i < decoded.TagsLength(); i++ {
				value += int64(len(decoded.Tags(i)))
			}
			return value, err
		}, func(t testing.TB, data []byte) {
			var decoded model.UserFlatbuf
			if err := flatbuffers.Deserialize(data, &decoded); err != nil {
				t.Fatal(err)
			}
			tags := make([]string, decoded.TagsLength())
			for i := range tags {
				tags[i] = string(decoded.Tags(i))
			}
			checkUser(t, user, decoded.Id(), string(decoded.Name()), string(decoded.Email()), tags)
		}},
	}
}

func readFields(id int64, name, email string, tags []string) int64 {
	value := id + int64(len(name)+len(email))
	for _, tag := range tags {
		value += int64(len(tag))
	}
	return value
}

func checkUser(t testing.TB, want *model.User, id int64, name, email string, tags []string) {
	t.Helper()
	if id != want.ID || name != want.Name || email != want.Email || !slices.Equal(tags, want.Tags) {
		t.Fatalf("round trip: got {%d %q %q %q}, want %+v", id, name, email, tags, want)
	}
}

func (c codecCase) prepare(t testing.TB) []byte {
	t.Helper()
	data, err := c.Serialize(c.input)
	if err != nil {
		t.Fatal(err)
	}
	c.validate(t, data)
	return data
}

func TestRoundTrip(t *testing.T) {
	for _, codec := range codecCases() {
		t.Run(codec.Name(), func(t *testing.T) {
			codec.prepare(t)
		})
	}
}

func BenchmarkSerialization(b *testing.B) {
	for _, codec := range codecCases() {
		b.Run(codec.Name(), func(b *testing.B) {
			data := codec.prepare(b)
			b.Run("Encode", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, err := codec.Serialize(codec.input); err != nil {
						b.Fatal(err)
					}
				}
				b.ReportMetric(float64(len(data)), "payload-B")
			})
			b.Run("DecodeAndRead", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if value, err := codec.read(data); err != nil || value == 0 {
						b.Fatalf("read fields: value=%d, err=%v", value, err)
					}
				}
				b.ReportMetric(float64(len(data)), "payload-B")
			})
			b.Run("RoundTrip", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					encoded, err := codec.Serialize(codec.input)
					if err != nil {
						b.Fatal(err)
					}
					if value, err := codec.read(encoded); err != nil || value == 0 {
						b.Fatalf("read fields: value=%d, err=%v", value, err)
					}
				}
				b.ReportMetric(float64(len(data)), "payload-B")
			})
		})
	}
}
