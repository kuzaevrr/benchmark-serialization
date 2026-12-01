package main

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"testing"

	"go-benchmark/format"
	"go-benchmark/model"
)

const corpusSize = 4096
const tagsPerUser = 1024

type codecCase struct {
	format.SerializationFormat
	input    func(*model.User) any
	read     func([]byte) (int64, error)
	validate func(testing.TB, *model.User, []byte)
}

func codecCases() []codecCase {
	userInput := func(user *model.User) any { return user }
	protoInput := func(user *model.User) any {
		return &model.UserProto{Id: user.ID, Name: user.Name, Email: user.Email, Tags: user.Tags}
	}

	standard := func(codec format.SerializationFormat) codecCase {
		return codecCase{codec, userInput, func(data []byte) (int64, error) {
			var decoded model.User
			err := codec.Deserialize(data, &decoded)
			return readFields(decoded.ID, decoded.Name, decoded.Email, decoded.Tags), err
		}, func(t testing.TB, user *model.User, data []byte) {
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
		{protobuf, protoInput, func(data []byte) (int64, error) {
			var decoded model.UserProto
			err := protobuf.Deserialize(data, &decoded)
			return readFields(decoded.Id, decoded.Name, decoded.Email, decoded.Tags), err
		}, func(t testing.TB, user *model.User, data []byte) {
			var decoded model.UserProto
			if err := protobuf.Deserialize(data, &decoded); err != nil {
				t.Fatal(err)
			}
			checkUser(t, user, decoded.Id, decoded.Name, decoded.Email, decoded.Tags)
		}},
		{flatbuffers, userInput, func(data []byte) (int64, error) {
			var decoded model.UserFlatbuf
			err := flatbuffers.Deserialize(data, &decoded)
			value := decoded.Id() + int64(len(decoded.Name())+len(decoded.Email()))
			for i := 0; i < decoded.TagsLength(); i++ {
				value += int64(len(decoded.Tags(i)))
			}
			return value, err
		}, func(t testing.TB, user *model.User, data []byte) {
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

type benchmarkRecord struct {
	input   any
	payload []byte
}

func (c codecCase) prepare(t testing.TB) []benchmarkRecord {
	t.Helper()
	records := make([]benchmarkRecord, corpusSize)
	for i := range records {
		// Use the same deterministic pseudorandom text in Go and Java.
		seed := "benchmark-user:" + strconv.Itoa(i)
		digest := sha256.Sum256([]byte(seed))
		random := hex.EncodeToString(digest[:])
		tags := make([]string, tagsPerUser)
		for j := range tags {
			tagDigest := sha256.Sum256([]byte(seed + ":tag:" + strconv.Itoa(j)))
			tags[j] = hex.EncodeToString(tagDigest[:16])
		}
		user := &model.User{
			ID: 10000 + int64(i), Name: random[:16],
			Email: random[16:28] + "@example.com",
			Tags:  tags,
		}
		input := c.input(user)
		data, err := c.Serialize(input)
		if err != nil {
			t.Fatal(err)
		}
		c.validate(t, user, data)
		if i > 0 && len(data) != len(records[0].payload) {
			t.Fatalf("record %d: payload size %d, want %d", i, len(data), len(records[0].payload))
		}
		records[i] = benchmarkRecord{input: input, payload: data}
	}
	return records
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
			records := codec.prepare(b)
			payloadSize := float64(len(records[0].payload))
			b.Run("Encode", func(b *testing.B) {
				b.ReportAllocs()
				index := 0
				for b.Loop() {
					record := records[index]
					index = (index + 1) % corpusSize
					if _, err := codec.Serialize(record.input); err != nil {
						b.Fatal(err)
					}
				}
				b.ReportMetric(payloadSize, "payload-B")
			})
			b.Run("DecodeAndRead", func(b *testing.B) {
				b.ReportAllocs()
				index := 0
				for b.Loop() {
					record := records[index]
					index = (index + 1) % corpusSize
					if value, err := codec.read(record.payload); err != nil || value == 0 {
						b.Fatalf("read fields: value=%d, err=%v", value, err)
					}
				}
				b.ReportMetric(payloadSize, "payload-B")
			})
			b.Run("RoundTrip", func(b *testing.B) {
				b.ReportAllocs()
				index := 0
				for b.Loop() {
					record := records[index]
					index = (index + 1) % corpusSize
					encoded, err := codec.Serialize(record.input)
					if err != nil {
						b.Fatal(err)
					}
					if value, err := codec.read(encoded); err != nil || value == 0 {
						b.Fatalf("read fields: value=%d, err=%v", value, err)
					}
				}
				b.ReportMetric(payloadSize, "payload-B")
			})
		})
	}
}
