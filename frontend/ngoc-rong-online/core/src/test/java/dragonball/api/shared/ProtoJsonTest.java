package dragonball.api.shared;

import com.google.gson.JsonParser;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;

class ProtoJsonTest {
    @Test
    void parsesNumberAndProtoJsonObject() {
        assertEquals(1234L, ProtoJson.parseLong(JsonParser.parseString("1234")));

        String protoLong = "{\"low\":1234,\"high\":0}";
        assertEquals(1234L, ProtoJson.parseLong(JsonParser.parseString(protoLong)));
    }

    @Test
    void missingAndNullReturnZero() {
        assertEquals(0L, ProtoJson.parseLong(null));
        assertEquals(0L, ProtoJson.parseLong(JsonParser.parseString("null")));
    }
}
