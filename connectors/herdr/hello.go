package herdrcore

// CoreInfo identifies a herdr-core instance permanently across restarts.
type CoreInfo struct {
	// ID is the permanent random core identifier, reset only when state is wiped.
	ID string `json:"id"`
	// Name is the core's display name (the hostname by default).
	Name string `json:"name"`
}

// LoginSession describes the OS login session inherited by the core process.
type LoginSession struct {
	// ID is the OS login session identifier.
	ID uint32 `json:"id"`
	// User is the OS user identifier that owns the session.
	User uint32 `json:"user"`
	// GUI reports whether the session originated from a GUI login (nil when unknown).
	GUI *bool `json:"gui,omitempty"`
}

// HelloOptions configures a manual [Client.Hello] handshake request.
type HelloOptions struct {
	// Generation is the protocol generation spoken by the caller. When nil,
	// [ProtocolGeneration] (1) is sent.
	Generation *uint32
	// Framed requests switching the connection to binary framed mode after the
	// reply. Plain line-delimited calls should leave this nil or false.
	Framed *bool
	// Core identifies a peer core dialing in.
	Core *CoreInfo
	// CallsYou sets the name the peer core uses for this core.
	CallsYou *string
	// Features lists optional protocol features supported by the caller.
	Features []string
}

// helloRequest is the wire payload for the `hello` RPC method.
type helloRequest struct {
	// Generation is the protocol generation spoken by the caller.
	Generation *uint32 `json:"generation,omitempty"`
	// Framed requests switching to framed mode after the reply.
	Framed *bool `json:"framed,omitempty"`
	// Core identifies a peer core dialing in.
	Core *CoreInfo `json:"core,omitempty"`
	// CallsYou sets the peer's display name for this core.
	CallsYou *string `json:"calls_you,omitempty"`
	// Features lists caller features.
	Features []string `json:"features,omitempty"`
}

// HelloResult is the response returned by the `hello` handshake method.
type HelloResult struct {
	// Generation is the protocol generation spoken by the core.
	Generation uint32 `json:"generation"`
	// Version is the herdr-core version string (for example "0.1.23").
	Version string `json:"version"`
	// Core identifies the connected core instance.
	Core CoreInfo `json:"core"`
	// Framed reports whether this connection switched to framed mode.
	Framed bool `json:"framed"`
	// Methods lists all JSON-RPC method names supported by this core.
	Methods []string `json:"methods"`
	// Features lists optional protocol features advertised by this core.
	Features []string `json:"features"`
	// KeepsRunningAfterLogout reports whether systemd lingering is enabled
	// (nil when unsupported, not applicable, or unknown).
	KeepsRunningAfterLogout *bool `json:"keeps_running_after_logout,omitempty"`
	// LogoutLingerUser is the account name for `loginctl enable-linger`, if applicable.
	LogoutLingerUser *string `json:"logout_linger_user,omitempty"`
	// LoginSession is the OS login session inherited by the core, when available.
	LoginSession *LoginSession `json:"login_session,omitempty"`
}
