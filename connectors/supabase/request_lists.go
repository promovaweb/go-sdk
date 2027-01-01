package supabase

import "encoding/json"

// MarshalJSON encodes InviteExternalUserJITAccessBody ensuring required Roles
// never serializes as JSON null without mutating the caller's value.
func (x InviteExternalUserJITAccessBody) MarshalJSON() ([]byte, error) {
	type alias InviteExternalUserJITAccessBody
	out := alias(x)
	if out.Roles == nil {
		out.Roles = []InviteExternalUserJITAccessBodyRolesItem{}
	}
	return json.Marshal(out)
}

// MarshalJSON encodes RemoveNetworkBanRequest ensuring required Ipv4Addresses
// never serializes as JSON null without mutating the caller's value.
func (x RemoveNetworkBanRequest) MarshalJSON() ([]byte, error) {
	type alias RemoveNetworkBanRequest
	out := alias(x)
	if out.Ipv4Addresses == nil {
		out.Ipv4Addresses = []string{}
	}
	return json.Marshal(out)
}
