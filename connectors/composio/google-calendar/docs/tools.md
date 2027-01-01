# Lista de ferramentas do toolkit Google Calendar (50 ações)

Referência das 50 ferramentas do toolkit Google Calendar na Composio cobertas pelo pacote `calendar`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/googlecalendar>
- **Versão fixada padrão (`DefaultVersion`)**: `20261221_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `BatchEvents` | `GOOGLECALENDAR_BATCH_EVENTS` | Eventos | Escrita irreversível, sem retry |
| `ClearCalendar` | `GOOGLECALENDAR_CLEAR_CALENDAR` | Calendários | Exclusão definitiva, sem retry |
| `CreateCalendar` | `GOOGLECALENDAR_CREATE_CALENDAR` | Calendários | Escrita, sem retry |
| `CreateEvent` | `GOOGLECALENDAR_CREATE_EVENT` | Eventos | Escrita, sem retry |
| `DeleteACL` | `GOOGLECALENDAR_ACL_DELETE` | Permissões (ACL) | Exclusão, sem retry |
| `DeleteCalendar` | `GOOGLECALENDAR_CALENDARS_DELETE` | Calendários | Exclusão definitiva, sem retry |
| `DeleteCalendarListEntry` | `GOOGLECALENDAR_CALENDAR_LIST_DELETE` | Lista de calendários | Exclusão, sem retry |
| `DeleteEvent` | `GOOGLECALENDAR_DELETE_EVENT` | Eventos | Exclusão definitiva, sem retry |
| `DuplicateCalendar` | `GOOGLECALENDAR_DUPLICATE_CALENDAR` | Calendários | Escrita, sem retry |
| `FindEvent` | `GOOGLECALENDAR_FIND_EVENT` | Eventos | Leitura |
| `FindFreeSlots` | `GOOGLECALENDAR_FIND_FREE_SLOTS` | Disponibilidade | Leitura |
| `GetACL` | `GOOGLECALENDAR_ACL_GET` | Permissões (ACL) | Leitura |
| `GetCalendar` | `GOOGLECALENDAR_GET_CALENDAR` | Calendários | Leitura |
| `GetCalendarListEntry` | `GOOGLECALENDAR_CALENDAR_LIST_GET` | Lista de calendários | Leitura |
| `GetCalendarProfile` | `GOOGLECALENDAR_GET_CALENDAR_PROFILE` | Configurações e conta | `Deprecated`, prefira `GetCalendarListEntry`; Leitura |
| `GetColors` | `GOOGLECALENDAR_COLORS_GET` | Configurações e conta | Leitura |
| `GetCurrentDateTime` | `GOOGLECALENDAR_GET_CURRENT_DATE_TIME` | Configurações e conta | Leitura |
| `GetCurrentUser` | `GOOGLECALENDAR_GET_CURRENT_USER` | Configurações e conta | Leitura |
| `GetEvent` | `GOOGLECALENDAR_EVENTS_GET` | Eventos | Leitura |
| `GetSetting` | `GOOGLECALENDAR_SETTINGS_GET` | Configurações e conta | Leitura |
| `ImportEvent` | `GOOGLECALENDAR_EVENTS_IMPORT` | Eventos | Escrita, sem retry |
| `InsertACL` | `GOOGLECALENDAR_ACL_INSERT` | Permissões (ACL) | Escrita, sem retry |
| `InsertCalendarListEntry` | `GOOGLECALENDAR_CALENDAR_LIST_INSERT` | Lista de calendários | Escrita, sem retry |
| `ListACLs` | `GOOGLECALENDAR_ACL_LIST` | Permissões (ACL) | Leitura |
| `ListBuildings` | `GOOGLECALENDAR_LIST_BUILDINGS` | Recursos do Workspace | Leitura |
| `ListCalendarResources` | `GOOGLECALENDAR_LIST_CALENDAR_RESOURCES` | Recursos do Workspace | Leitura |
| `ListCalendars` | `GOOGLECALENDAR_LIST_CALENDARS` | Lista de calendários | Leitura |
| `ListEventInstances` | `GOOGLECALENDAR_EVENTS_INSTANCES` | Eventos | Leitura |
| `ListEvents` | `GOOGLECALENDAR_EVENTS_LIST` | Eventos | Leitura |
| `ListEventsAllCalendars` | `GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS` | Eventos | Leitura |
| `ListSettings` | `GOOGLECALENDAR_SETTINGS_LIST` | Configurações e conta | Leitura |
| `ListSettingsLegacy` | `GOOGLECALENDAR_LIST_SETTINGS` | Configurações e conta | `Deprecated`, prefira `ListSettings`; Leitura |
| `MoveEvent` | `GOOGLECALENDAR_EVENTS_MOVE` | Eventos | Escrita, sem retry |
| `PatchACL` | `GOOGLECALENDAR_ACL_PATCH` | Permissões (ACL) | Escrita, sem retry |
| `PatchCalendar` | `GOOGLECALENDAR_PATCH_CALENDAR` | Calendários | Escrita, sem retry |
| `PatchCalendarListEntry` | `GOOGLECALENDAR_CALENDAR_LIST_PATCH` | Lista de calendários | Escrita, sem retry |
| `PatchEvent` | `GOOGLECALENDAR_PATCH_EVENT` | Eventos | Escrita, sem retry |
| `QueryFreeBusy` | `GOOGLECALENDAR_FREE_BUSY_QUERY` | Disponibilidade | Leitura |
| `QuickAddEvent` | `GOOGLECALENDAR_QUICK_ADD` | Eventos | Escrita, sem retry |
| `RemoveAttendee` | `GOOGLECALENDAR_REMOVE_ATTENDEE` | Eventos | Escrita, sem retry |
| `StopChannel` | `GOOGLECALENDAR_CHANNELS_STOP` | Notificações e canais | Escrita, sem retry |
| `SyncEvents` | `GOOGLECALENDAR_SYNC_EVENTS` | Eventos | `Deprecated`, prefira `ListEvents`; Leitura |
| `UpdateACL` | `GOOGLECALENDAR_ACL_UPDATE` | Permissões (ACL) | Escrita, sem retry |
| `UpdateCalendar` | `GOOGLECALENDAR_CALENDARS_UPDATE` | Calendários | Escrita, sem retry |
| `UpdateCalendarListEntry` | `GOOGLECALENDAR_CALENDAR_LIST_UPDATE` | Lista de calendários | Escrita, sem retry |
| `UpdateEvent` | `GOOGLECALENDAR_UPDATE_EVENT` | Eventos | Escrita, sem retry |
| `WatchACLs` | `GOOGLECALENDAR_ACL_WATCH` | Notificações e canais | Escrita, sem retry |
| `WatchCalendarList` | `GOOGLECALENDAR_CALENDAR_LIST_WATCH` | Notificações e canais | Escrita, sem retry |
| `WatchEvents` | `GOOGLECALENDAR_EVENTS_WATCH` | Notificações e canais | Escrita, sem retry |
| `WatchSettings` | `GOOGLECALENDAR_SETTINGS_WATCH` | Notificações e canais | Escrita, sem retry |
