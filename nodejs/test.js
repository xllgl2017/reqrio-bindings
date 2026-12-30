const {
    ja4,
    post_form,
    post_json,
    get,
    client_hello,
    ja3,
    custom_fingerprint,
    flow_reader,
    finger_builtin, tlcp
} = require("./example");
const {Websocket} = require("./ws");
const {Fingerprint, Session} = require("./index.js")
const fs = require("fs");

function read_auth() {
    const fs = require("fs");
    let token;
    try {
        token = fs.readFileSync('../../AUTH', 'utf8')
    } catch (e) {
        token = "";
    }
    return token
}

async function test_ws() {
    try {
        let ws = new Websocket();
        ws.open_raw("wss://echo.websocket.org", "");
        let frame = ws.read();
        console.log("WS frame:", frame);
        ws.close();
    } catch (e) {
        console.error("WS error:", e.message);
    }
}


function test_finger_adv() {
    let session = new Session();
    let fingerprint = Fingerprint.fromFingerIdx(session.library, 10, read_auth(),"../..");
    console.log(fingerprint.browser_finger())
}


get();
post_form();
post_json();
ja3();
ja4();
client_hello();
custom_fingerprint()
flow_reader()
finger_builtin("win-x64-edge-148")
tlcp();
test_finger_adv();