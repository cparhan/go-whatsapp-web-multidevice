package whatsapp

import (
	"context"

	"github.com/sirupsen/logrus"
)

// Connection-lifecycle webhook events. Upstream GOWA only forwarded
// message-shaped events; Klosr's pairing reconciler needs to know when a
// device pairs / connects / logs out so it can flip the row in `wa_sessions`
// without polling. Three event names are emitted:
//
//   - `connection.paired`     — fired from PairSuccess. First successful link
//                                of a fresh device. Payload: jid, business_name,
//                                platform.
//   - `connection.connected`  — fired from Connected/PushNameSetting handler.
//                                Device socket is up and ready to send/receive.
//                                Payload: jid, display_name.
//   - `connection.logged_out` — fired from LoggedOut. WhatsApp kicked the
//                                device (user removed it from "Linked devices").
//                                Payload: empty.
const (
	EventTypeConnectionPaired    = "connection.paired"
	EventTypeConnectionConnected = "connection.connected"
	EventTypeConnectionLoggedOut = "connection.logged_out"
)

// forwardConnectionEvent forwards a connection-lifecycle event to all
// configured webhook URLs. Pulls the device id from context; falls back to
// empty string if none is present (caller is responsible for ensuring the
// dispatcher already wrapped the context via ContextWithDevice).
func forwardConnectionEvent(ctx context.Context, eventName string, extra map[string]any) {
	deviceID := ""
	if inst, ok := DeviceFromContext(ctx); ok && inst != nil {
		deviceID = inst.ID()
	}
	payload := map[string]any{
		"event":     eventName,
		"device_id": deviceID,
		"payload":   extra,
	}
	if err := forwardPayloadToConfiguredWebhooks(ctx, payload, eventName); err != nil {
		logrus.Warnf("forward %s webhook failed: %v", eventName, err)
	}
}
