package calendarmcp

// CatalogEntry maps one exported context method of *calendar.Client either to
// the MCP group and exposed tool name implementing it, or to the objective
// reason it is intentionally excluded from the MCP server.
type CatalogEntry struct {
	// Method is the exported method name on *calendar.Client.
	Method string
	// Group is the MCP tool group exposing this operation (empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (empty when excluded).
	Tool string
	// ExcludedReason explains why the operation is excluded (empty when exposed).
	ExcludedReason string
}

// OperationCatalog returns the complete, exhaustive catalog of all 54 exported
// context operations on *calendar.Client.
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		{Method: "BatchEvents", ExcludedReason: "alternative or bulk event mutation superseded by confirmed create_event, update_event, cancel_event, and rsvp_event"},
		{Method: "ClearCalendar", ExcludedReason: "deleting or clearing an entire Google Calendar is permanently excluded from the MCP server"},
		{Method: "CreateCalendar", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "CreateEvent", Group: "events_write", Tool: "gcal_create_event"},
		{Method: "CreateMeeting", ExcludedReason: "high-level Go helper wrapper over raw Composio actions already covered by the MCP tools"},
		{Method: "DeleteACL", ExcludedReason: "calendar sharing ACL mutations/inspection sit outside the core MCP scope"},
		{Method: "DeleteCalendar", ExcludedReason: "deleting or clearing an entire Google Calendar is permanently excluded from the MCP server"},
		{Method: "DeleteCalendarListEntry", ExcludedReason: "deleting or clearing an entire Google Calendar is permanently excluded from the MCP server"},
		{Method: "DeleteEvent", Group: "events_write", Tool: "gcal_cancel_event"},
		{Method: "DuplicateCalendar", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "FindEvent", Group: "events", Tool: "gcal_find_events"},
		{Method: "FindFreeSlots", Group: "availability", Tool: "gcal_find_free_slots"},
		{Method: "FreeSlots", ExcludedReason: "high-level Go helper wrapper over raw Composio actions already covered by the MCP tools"},
		{Method: "GetACL", ExcludedReason: "calendar sharing ACL mutations/inspection sit outside the core MCP scope"},
		{Method: "GetCalendar", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "GetCalendarListEntry", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "GetCalendarProfile", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "GetColors", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "GetCurrentDateTime", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "GetCurrentUser", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "GetEvent", Group: "events", Tool: "gcal_get_event"},
		{Method: "GetSetting", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "ImportEvent", ExcludedReason: "alternative or bulk event mutation superseded by confirmed create_event, update_event, cancel_event, and rsvp_event"},
		{Method: "InsertACL", ExcludedReason: "calendar sharing ACL mutations/inspection sit outside the core MCP scope"},
		{Method: "InsertCalendarListEntry", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "ListACLs", ExcludedReason: "calendar sharing ACL mutations/inspection sit outside the core MCP scope"},
		{Method: "ListBuildings", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "ListCalendarResources", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "ListCalendars", Group: "calendars", Tool: "gcal_list_calendars"},
		{Method: "ListEventInstances", Group: "events", Tool: "gcal_list_event_instances"},
		{Method: "ListEvents", Group: "events", Tool: "gcal_get_today_events"},
		{Method: "ListEventsAllCalendars", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "ListSettings", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "ListSettingsLegacy", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "MoveEvent", ExcludedReason: "alternative or bulk event mutation superseded by confirmed create_event, update_event, cancel_event, and rsvp_event"},
		{Method: "PatchACL", ExcludedReason: "calendar sharing ACL mutations/inspection sit outside the core MCP scope"},
		{Method: "PatchCalendar", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "PatchCalendarListEntry", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "PatchEvent", Group: "events_write", Tool: "gcal_update_event"},
		{Method: "QueryFreeBusy", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "QuickAddEvent", ExcludedReason: "alternative or bulk event mutation superseded by confirmed create_event, update_event, cancel_event, and rsvp_event"},
		{Method: "RemoveAttendee", ExcludedReason: "alternative or bulk event mutation superseded by confirmed create_event, update_event, cancel_event, and rsvp_event"},
		{Method: "RescheduleEvent", ExcludedReason: "high-level Go helper wrapper over raw Composio actions already covered by the MCP tools"},
		{Method: "StopChannel", ExcludedReason: "webhook push channels accept external callback URLs and are excluded for security"},
		{Method: "SyncEvents", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "UpcomingEvents", ExcludedReason: "high-level Go helper wrapper over raw Composio actions already covered by the MCP tools"},
		{Method: "UpdateACL", ExcludedReason: "calendar sharing ACL mutations/inspection sit outside the core MCP scope"},
		{Method: "UpdateCalendar", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "UpdateCalendarListEntry", ExcludedReason: "secondary calendar metadata or administration sits outside the core MCP operational scope"},
		{Method: "UpdateEvent", ExcludedReason: "alternative or bulk event mutation superseded by confirmed create_event, update_event, cancel_event, and rsvp_event"},
		{Method: "WatchACLs", ExcludedReason: "calendar sharing ACL mutations/inspection sit outside the core MCP scope"},
		{Method: "WatchCalendarList", ExcludedReason: "webhook push channels accept external callback URLs and are excluded for security"},
		{Method: "WatchEvents", ExcludedReason: "webhook push channels accept external callback URLs and are excluded for security"},
		{Method: "WatchSettings", ExcludedReason: "webhook push channels accept external callback URLs and are excluded for security"},
	}
}
