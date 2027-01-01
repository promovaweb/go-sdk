package mautic

import "encoding/json"

// batchMeta captures the shared per-item statusCodes and errors fields on
// Mautic batch API responses.
type batchMeta struct {
	// StatusCodes holds per-item HTTP status codes returned by Mautic.
	StatusCodes ListMap[FlexInt] `json:"statusCodes"`
	// Errors holds raw per-item error entries returned by Mautic.
	Errors json.RawMessage `json:"errors"`
}

// envelopeCodec decodes typed single-entity, list-page, and batch envelopes
// for a Mautic REST API v1 resource.
type envelopeCodec[T any] struct {
	// single unmarshals a single-entity envelope and returns nil when the key is absent.
	single func([]byte) (*T, error)
	// page unmarshals a list-page envelope.
	page func([]byte) (Page[T], error)
	// batch unmarshals a batch response envelope.
	batch func([]byte) (ListMap[T], batchMeta, error)
}

// contactSingleEnvelope models the Mautic single-entity response for [Contact].
type contactSingleEnvelope struct {
	// Item holds the decoded [Contact] under "contact".
	Item *Contact `json:"contact"`
}

// contactPageEnvelope models the Mautic list response for [Contact].
type contactPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "contacts".
	Items ListMap[Contact] `json:"contacts"`
}

// contactBatchEnvelope models the Mautic batch response for [Contact].
type contactBatchEnvelope struct {
	// Items holds the decoded batch items under "contacts".
	Items ListMap[Contact] `json:"contacts"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// contactCodec returns the typed [envelopeCodec] for [Contact].
func contactCodec() envelopeCodec[Contact] {
	return envelopeCodec[Contact]{
		single: func(data []byte) (*Contact, error) {
			var env contactSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Contact], error) {
			var env contactPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Contact]{Total: int(env.Total), Items: []Contact(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Contact], batchMeta, error) {
			var env contactBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// segmentSingleEnvelope models the Mautic single-entity response for [Segment].
type segmentSingleEnvelope struct {
	// Item holds the decoded [Segment] under "list".
	Item *Segment `json:"list"`
}

// segmentPageEnvelope models the Mautic list response for [Segment].
type segmentPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "lists".
	Items ListMap[Segment] `json:"lists"`
}

// segmentBatchEnvelope models the Mautic batch response for [Segment].
type segmentBatchEnvelope struct {
	// Items holds the decoded batch items under "lists".
	Items ListMap[Segment] `json:"lists"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// segmentCodec returns the typed [envelopeCodec] for [Segment].
func segmentCodec() envelopeCodec[Segment] {
	return envelopeCodec[Segment]{
		single: func(data []byte) (*Segment, error) {
			var env segmentSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Segment], error) {
			var env segmentPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Segment]{Total: int(env.Total), Items: []Segment(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Segment], batchMeta, error) {
			var env segmentBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// campaignSingleEnvelope models the Mautic single-entity response for [Campaign].
type campaignSingleEnvelope struct {
	// Item holds the decoded [Campaign] under "campaign".
	Item *Campaign `json:"campaign"`
}

// campaignPageEnvelope models the Mautic list response for [Campaign].
type campaignPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "campaigns".
	Items ListMap[Campaign] `json:"campaigns"`
}

// campaignBatchEnvelope models the Mautic batch response for [Campaign].
type campaignBatchEnvelope struct {
	// Items holds the decoded batch items under "campaigns".
	Items ListMap[Campaign] `json:"campaigns"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// campaignCodec returns the typed [envelopeCodec] for [Campaign].
func campaignCodec() envelopeCodec[Campaign] {
	return envelopeCodec[Campaign]{
		single: func(data []byte) (*Campaign, error) {
			var env campaignSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Campaign], error) {
			var env campaignPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Campaign]{Total: int(env.Total), Items: []Campaign(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Campaign], batchMeta, error) {
			var env campaignBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// campaignEventSingleEnvelope models the Mautic single-entity response for [CampaignEvent].
type campaignEventSingleEnvelope struct {
	// Item holds the decoded [CampaignEvent] under "event".
	Item *CampaignEvent `json:"event"`
}

// campaignEventPageEnvelope models the Mautic list response for [CampaignEvent].
type campaignEventPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "events".
	Items ListMap[CampaignEvent] `json:"events"`
}

// campaignEventBatchEnvelope models the Mautic batch response for [CampaignEvent].
type campaignEventBatchEnvelope struct {
	// Items holds the decoded batch items under "events".
	Items ListMap[CampaignEvent] `json:"events"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// campaignEventCodec returns the typed [envelopeCodec] for [CampaignEvent].
func campaignEventCodec() envelopeCodec[CampaignEvent] {
	return envelopeCodec[CampaignEvent]{
		single: func(data []byte) (*CampaignEvent, error) {
			var env campaignEventSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[CampaignEvent], error) {
			var env campaignEventPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[CampaignEvent]{Total: int(env.Total), Items: []CampaignEvent(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[CampaignEvent], batchMeta, error) {
			var env campaignEventBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// emailSingleEnvelope models the Mautic single-entity response for [Email].
type emailSingleEnvelope struct {
	// Item holds the decoded [Email] under "email".
	Item *Email `json:"email"`
}

// emailPageEnvelope models the Mautic list response for [Email].
type emailPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "emails".
	Items ListMap[Email] `json:"emails"`
}

// emailBatchEnvelope models the Mautic batch response for [Email].
type emailBatchEnvelope struct {
	// Items holds the decoded batch items under "emails".
	Items ListMap[Email] `json:"emails"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// emailCodec returns the typed [envelopeCodec] for [Email].
func emailCodec() envelopeCodec[Email] {
	return envelopeCodec[Email]{
		single: func(data []byte) (*Email, error) {
			var env emailSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Email], error) {
			var env emailPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Email]{Total: int(env.Total), Items: []Email(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Email], batchMeta, error) {
			var env emailBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// formSingleEnvelope models the Mautic single-entity response for [Form].
type formSingleEnvelope struct {
	// Item holds the decoded [Form] under "form".
	Item *Form `json:"form"`
}

// formPageEnvelope models the Mautic list response for [Form].
type formPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "forms".
	Items ListMap[Form] `json:"forms"`
}

// formBatchEnvelope models the Mautic batch response for [Form].
type formBatchEnvelope struct {
	// Items holds the decoded batch items under "forms".
	Items ListMap[Form] `json:"forms"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// formCodec returns the typed [envelopeCodec] for [Form].
func formCodec() envelopeCodec[Form] {
	return envelopeCodec[Form]{
		single: func(data []byte) (*Form, error) {
			var env formSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Form], error) {
			var env formPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Form]{Total: int(env.Total), Items: []Form(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Form], batchMeta, error) {
			var env formBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// companySingleEnvelope models the Mautic single-entity response for [Company].
type companySingleEnvelope struct {
	// Item holds the decoded [Company] under "company".
	Item *Company `json:"company"`
}

// companyPageEnvelope models the Mautic list response for [Company].
type companyPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "companies".
	Items ListMap[Company] `json:"companies"`
}

// companyBatchEnvelope models the Mautic batch response for [Company].
type companyBatchEnvelope struct {
	// Items holds the decoded batch items under "companies".
	Items ListMap[Company] `json:"companies"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// companyCodec returns the typed [envelopeCodec] for [Company].
func companyCodec() envelopeCodec[Company] {
	return envelopeCodec[Company]{
		single: func(data []byte) (*Company, error) {
			var env companySingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Company], error) {
			var env companyPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Company]{Total: int(env.Total), Items: []Company(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Company], batchMeta, error) {
			var env companyBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// pointActionSingleEnvelope models the Mautic single-entity response for [PointAction].
type pointActionSingleEnvelope struct {
	// Item holds the decoded [PointAction] under "point".
	Item *PointAction `json:"point"`
}

// pointActionPageEnvelope models the Mautic list response for [PointAction].
type pointActionPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "points".
	Items ListMap[PointAction] `json:"points"`
}

// pointActionBatchEnvelope models the Mautic batch response for [PointAction].
type pointActionBatchEnvelope struct {
	// Items holds the decoded batch items under "points".
	Items ListMap[PointAction] `json:"points"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// pointActionCodec returns the typed [envelopeCodec] for [PointAction].
func pointActionCodec() envelopeCodec[PointAction] {
	return envelopeCodec[PointAction]{
		single: func(data []byte) (*PointAction, error) {
			var env pointActionSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[PointAction], error) {
			var env pointActionPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[PointAction]{Total: int(env.Total), Items: []PointAction(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[PointAction], batchMeta, error) {
			var env pointActionBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// pointTriggerSingleEnvelope models the Mautic single-entity response for [PointTrigger].
type pointTriggerSingleEnvelope struct {
	// Item holds the decoded [PointTrigger] under "trigger".
	Item *PointTrigger `json:"trigger"`
}

// pointTriggerPageEnvelope models the Mautic list response for [PointTrigger].
type pointTriggerPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "triggers".
	Items ListMap[PointTrigger] `json:"triggers"`
}

// pointTriggerBatchEnvelope models the Mautic batch response for [PointTrigger].
type pointTriggerBatchEnvelope struct {
	// Items holds the decoded batch items under "triggers".
	Items ListMap[PointTrigger] `json:"triggers"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// pointTriggerCodec returns the typed [envelopeCodec] for [PointTrigger].
func pointTriggerCodec() envelopeCodec[PointTrigger] {
	return envelopeCodec[PointTrigger]{
		single: func(data []byte) (*PointTrigger, error) {
			var env pointTriggerSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[PointTrigger], error) {
			var env pointTriggerPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[PointTrigger]{Total: int(env.Total), Items: []PointTrigger(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[PointTrigger], batchMeta, error) {
			var env pointTriggerBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// pointGroupSingleEnvelope models the Mautic single-entity response for [PointGroup].
type pointGroupSingleEnvelope struct {
	// Item holds the decoded [PointGroup] under "pointGroup".
	Item *PointGroup `json:"pointGroup"`
}

// pointGroupPageEnvelope models the Mautic list response for [PointGroup].
type pointGroupPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "pointGroups".
	Items ListMap[PointGroup] `json:"pointGroups"`
}

// pointGroupBatchEnvelope models the Mautic batch response for [PointGroup].
type pointGroupBatchEnvelope struct {
	// Items holds the decoded batch items under "pointGroups".
	Items ListMap[PointGroup] `json:"pointGroups"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// pointGroupCodec returns the typed [envelopeCodec] for [PointGroup].
func pointGroupCodec() envelopeCodec[PointGroup] {
	return envelopeCodec[PointGroup]{
		single: func(data []byte) (*PointGroup, error) {
			var env pointGroupSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[PointGroup], error) {
			var env pointGroupPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[PointGroup]{Total: int(env.Total), Items: []PointGroup(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[PointGroup], batchMeta, error) {
			var env pointGroupBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// pointInsightSingleEnvelope models the Mautic single-entity response for [PointInsight].
type pointInsightSingleEnvelope struct {
	// Item holds the decoded [PointInsight] under "pointInsight".
	Item *PointInsight `json:"pointInsight"`
}

// pointInsightPageEnvelope models the Mautic list response for [PointInsight].
type pointInsightPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "pointInsights".
	Items ListMap[PointInsight] `json:"pointInsights"`
}

// pointInsightBatchEnvelope models the Mautic batch response for [PointInsight].
type pointInsightBatchEnvelope struct {
	// Items holds the decoded batch items under "pointInsights".
	Items ListMap[PointInsight] `json:"pointInsights"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// pointInsightCodec returns the typed [envelopeCodec] for [PointInsight].
func pointInsightCodec() envelopeCodec[PointInsight] {
	return envelopeCodec[PointInsight]{
		single: func(data []byte) (*PointInsight, error) {
			var env pointInsightSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[PointInsight], error) {
			var env pointInsightPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[PointInsight]{Total: int(env.Total), Items: []PointInsight(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[PointInsight], batchMeta, error) {
			var env pointInsightBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// tagSingleEnvelope models the Mautic single-entity response for [Tag].
type tagSingleEnvelope struct {
	// Item holds the decoded [Tag] under "tag".
	Item *Tag `json:"tag"`
}

// tagPageEnvelope models the Mautic list response for [Tag].
type tagPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "tags".
	Items ListMap[Tag] `json:"tags"`
}

// tagBatchEnvelope models the Mautic batch response for [Tag].
type tagBatchEnvelope struct {
	// Items holds the decoded batch items under "tags".
	Items ListMap[Tag] `json:"tags"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// tagCodec returns the typed [envelopeCodec] for [Tag].
func tagCodec() envelopeCodec[Tag] {
	return envelopeCodec[Tag]{
		single: func(data []byte) (*Tag, error) {
			var env tagSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Tag], error) {
			var env tagPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Tag]{Total: int(env.Total), Items: []Tag(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Tag], batchMeta, error) {
			var env tagBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// webhookSingleEnvelope models the Mautic single-entity response for [Webhook].
type webhookSingleEnvelope struct {
	// Item holds the decoded [Webhook] under "hook".
	Item *Webhook `json:"hook"`
}

// webhookPageEnvelope models the Mautic list response for [Webhook].
type webhookPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "hooks".
	Items ListMap[Webhook] `json:"hooks"`
}

// webhookBatchEnvelope models the Mautic batch response for [Webhook].
type webhookBatchEnvelope struct {
	// Items holds the decoded batch items under "hooks".
	Items ListMap[Webhook] `json:"hooks"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// webhookCodec returns the typed [envelopeCodec] for [Webhook].
func webhookCodec() envelopeCodec[Webhook] {
	return envelopeCodec[Webhook]{
		single: func(data []byte) (*Webhook, error) {
			var env webhookSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Webhook], error) {
			var env webhookPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Webhook]{Total: int(env.Total), Items: []Webhook(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Webhook], batchMeta, error) {
			var env webhookBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// fieldSingleEnvelope models the Mautic single-entity response for [Field].
type fieldSingleEnvelope struct {
	// Item holds the decoded [Field] under "field".
	Item *Field `json:"field"`
}

// fieldPageEnvelope models the Mautic list response for [Field].
type fieldPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "fields".
	Items ListMap[Field] `json:"fields"`
}

// fieldBatchEnvelope models the Mautic batch response for [Field].
type fieldBatchEnvelope struct {
	// Items holds the decoded batch items under "fields".
	Items ListMap[Field] `json:"fields"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// fieldCodec returns the typed [envelopeCodec] for [Field].
func fieldCodec() envelopeCodec[Field] {
	return envelopeCodec[Field]{
		single: func(data []byte) (*Field, error) {
			var env fieldSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Field], error) {
			var env fieldPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Field]{Total: int(env.Total), Items: []Field(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Field], batchMeta, error) {
			var env fieldBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// noteSingleEnvelope models the Mautic single-entity response for [Note].
type noteSingleEnvelope struct {
	// Item holds the decoded [Note] under "note".
	Item *Note `json:"note"`
}

// notePageEnvelope models the Mautic list response for [Note].
type notePageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "notes".
	Items ListMap[Note] `json:"notes"`
}

// noteBatchEnvelope models the Mautic batch response for [Note].
type noteBatchEnvelope struct {
	// Items holds the decoded batch items under "notes".
	Items ListMap[Note] `json:"notes"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// noteCodec returns the typed [envelopeCodec] for [Note].
func noteCodec() envelopeCodec[Note] {
	return envelopeCodec[Note]{
		single: func(data []byte) (*Note, error) {
			var env noteSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Note], error) {
			var env notePageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Note]{Total: int(env.Total), Items: []Note(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Note], batchMeta, error) {
			var env noteBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// stageSingleEnvelope models the Mautic single-entity response for [Stage].
type stageSingleEnvelope struct {
	// Item holds the decoded [Stage] under "stage".
	Item *Stage `json:"stage"`
}

// stagePageEnvelope models the Mautic list response for [Stage].
type stagePageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "stages".
	Items ListMap[Stage] `json:"stages"`
}

// stageBatchEnvelope models the Mautic batch response for [Stage].
type stageBatchEnvelope struct {
	// Items holds the decoded batch items under "stages".
	Items ListMap[Stage] `json:"stages"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// stageCodec returns the typed [envelopeCodec] for [Stage].
func stageCodec() envelopeCodec[Stage] {
	return envelopeCodec[Stage]{
		single: func(data []byte) (*Stage, error) {
			var env stageSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Stage], error) {
			var env stagePageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Stage]{Total: int(env.Total), Items: []Stage(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Stage], batchMeta, error) {
			var env stageBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// categorySingleEnvelope models the Mautic single-entity response for [Category].
type categorySingleEnvelope struct {
	// Item holds the decoded [Category] under "category".
	Item *Category `json:"category"`
}

// categoryPageEnvelope models the Mautic list response for [Category].
type categoryPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "categories".
	Items ListMap[Category] `json:"categories"`
}

// categoryBatchEnvelope models the Mautic batch response for [Category].
type categoryBatchEnvelope struct {
	// Items holds the decoded batch items under "categories".
	Items ListMap[Category] `json:"categories"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// categoryCodec returns the typed [envelopeCodec] for [Category].
func categoryCodec() envelopeCodec[Category] {
	return envelopeCodec[Category]{
		single: func(data []byte) (*Category, error) {
			var env categorySingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Category], error) {
			var env categoryPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Category]{Total: int(env.Total), Items: []Category(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Category], batchMeta, error) {
			var env categoryBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// deviceSingleEnvelope models the Mautic single-entity response for [Device].
type deviceSingleEnvelope struct {
	// Item holds the decoded [Device] under "device".
	Item *Device `json:"device"`
}

// devicePageEnvelope models the Mautic list response for [Device].
type devicePageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "devices".
	Items ListMap[Device] `json:"devices"`
}

// deviceBatchEnvelope models the Mautic batch response for [Device].
type deviceBatchEnvelope struct {
	// Items holds the decoded batch items under "devices".
	Items ListMap[Device] `json:"devices"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// deviceCodec returns the typed [envelopeCodec] for [Device].
func deviceCodec() envelopeCodec[Device] {
	return envelopeCodec[Device]{
		single: func(data []byte) (*Device, error) {
			var env deviceSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Device], error) {
			var env devicePageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Device]{Total: int(env.Total), Items: []Device(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Device], batchMeta, error) {
			var env deviceBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// projectSingleEnvelope models the Mautic single-entity response for [Project].
type projectSingleEnvelope struct {
	// Item holds the decoded [Project] under "project".
	Item *Project `json:"project"`
}

// projectPageEnvelope models the Mautic list response for [Project].
type projectPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "projects".
	Items ListMap[Project] `json:"projects"`
}

// projectBatchEnvelope models the Mautic batch response for [Project].
type projectBatchEnvelope struct {
	// Items holds the decoded batch items under "projects".
	Items ListMap[Project] `json:"projects"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// projectCodec returns the typed [envelopeCodec] for [Project].
func projectCodec() envelopeCodec[Project] {
	return envelopeCodec[Project]{
		single: func(data []byte) (*Project, error) {
			var env projectSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Project], error) {
			var env projectPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Project]{Total: int(env.Total), Items: []Project(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Project], batchMeta, error) {
			var env projectBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// assetSingleEnvelope models the Mautic single-entity response for [Asset].
type assetSingleEnvelope struct {
	// Item holds the decoded [Asset] under "asset".
	Item *Asset `json:"asset"`
}

// assetPageEnvelope models the Mautic list response for [Asset].
type assetPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "assets".
	Items ListMap[Asset] `json:"assets"`
}

// assetBatchEnvelope models the Mautic batch response for [Asset].
type assetBatchEnvelope struct {
	// Items holds the decoded batch items under "assets".
	Items ListMap[Asset] `json:"assets"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// assetCodec returns the typed [envelopeCodec] for [Asset].
func assetCodec() envelopeCodec[Asset] {
	return envelopeCodec[Asset]{
		single: func(data []byte) (*Asset, error) {
			var env assetSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Asset], error) {
			var env assetPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Asset]{Total: int(env.Total), Items: []Asset(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Asset], batchMeta, error) {
			var env assetBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// landingPageSingleEnvelope models the Mautic single-entity response for [LandingPage].
type landingPageSingleEnvelope struct {
	// Item holds the decoded [LandingPage] under "page".
	Item *LandingPage `json:"page"`
}

// landingPagePageEnvelope models the Mautic list response for [LandingPage].
type landingPagePageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "pages".
	Items ListMap[LandingPage] `json:"pages"`
}

// landingPageBatchEnvelope models the Mautic batch response for [LandingPage].
type landingPageBatchEnvelope struct {
	// Items holds the decoded batch items under "pages".
	Items ListMap[LandingPage] `json:"pages"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// landingPageCodec returns the typed [envelopeCodec] for [LandingPage].
func landingPageCodec() envelopeCodec[LandingPage] {
	return envelopeCodec[LandingPage]{
		single: func(data []byte) (*LandingPage, error) {
			var env landingPageSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[LandingPage], error) {
			var env landingPagePageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[LandingPage]{Total: int(env.Total), Items: []LandingPage(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[LandingPage], batchMeta, error) {
			var env landingPageBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// dynamicContentSingleEnvelope models the Mautic single-entity response for [DynamicContent].
type dynamicContentSingleEnvelope struct {
	// Item holds the decoded [DynamicContent] under "dynamicContent".
	Item *DynamicContent `json:"dynamicContent"`
}

// dynamicContentPageEnvelope models the Mautic list response for [DynamicContent].
type dynamicContentPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "dynamicContents".
	Items ListMap[DynamicContent] `json:"dynamicContents"`
}

// dynamicContentBatchEnvelope models the Mautic batch response for [DynamicContent].
type dynamicContentBatchEnvelope struct {
	// Items holds the decoded batch items under "dynamicContents".
	Items ListMap[DynamicContent] `json:"dynamicContents"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// dynamicContentCodec returns the typed [envelopeCodec] for [DynamicContent].
func dynamicContentCodec() envelopeCodec[DynamicContent] {
	return envelopeCodec[DynamicContent]{
		single: func(data []byte) (*DynamicContent, error) {
			var env dynamicContentSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[DynamicContent], error) {
			var env dynamicContentPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[DynamicContent]{Total: int(env.Total), Items: []DynamicContent(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[DynamicContent], batchMeta, error) {
			var env dynamicContentBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// smsSingleEnvelope models the Mautic single-entity response for [SMS].
type smsSingleEnvelope struct {
	// Item holds the decoded [SMS] under "sms".
	Item *SMS `json:"sms"`
}

// smsPageEnvelope models the Mautic list response for [SMS].
type smsPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "smses".
	Items ListMap[SMS] `json:"smses"`
}

// smsBatchEnvelope models the Mautic batch response for [SMS].
type smsBatchEnvelope struct {
	// Items holds the decoded batch items under "smses".
	Items ListMap[SMS] `json:"smses"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// smsCodec returns the typed [envelopeCodec] for [SMS].
func smsCodec() envelopeCodec[SMS] {
	return envelopeCodec[SMS]{
		single: func(data []byte) (*SMS, error) {
			var env smsSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[SMS], error) {
			var env smsPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[SMS]{Total: int(env.Total), Items: []SMS(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[SMS], batchMeta, error) {
			var env smsBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// reportSingleEnvelope models the Mautic single-entity response for [Report].
type reportSingleEnvelope struct {
	// Item holds the decoded [Report] under "report".
	Item *Report `json:"report"`
}

// reportPageEnvelope models the Mautic list response for [Report].
type reportPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "reports".
	Items ListMap[Report] `json:"reports"`
}

// reportBatchEnvelope models the Mautic batch response for [Report].
type reportBatchEnvelope struct {
	// Items holds the decoded batch items under "reports".
	Items ListMap[Report] `json:"reports"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// reportCodec returns the typed [envelopeCodec] for [Report].
func reportCodec() envelopeCodec[Report] {
	return envelopeCodec[Report]{
		single: func(data []byte) (*Report, error) {
			var env reportSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Report], error) {
			var env reportPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Report]{Total: int(env.Total), Items: []Report(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Report], batchMeta, error) {
			var env reportBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// userSingleEnvelope models the Mautic single-entity response for [User].
type userSingleEnvelope struct {
	// Item holds the decoded [User] under "user".
	Item *User `json:"user"`
}

// userPageEnvelope models the Mautic list response for [User].
type userPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "users".
	Items ListMap[User] `json:"users"`
}

// userBatchEnvelope models the Mautic batch response for [User].
type userBatchEnvelope struct {
	// Items holds the decoded batch items under "users".
	Items ListMap[User] `json:"users"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// userCodec returns the typed [envelopeCodec] for [User].
func userCodec() envelopeCodec[User] {
	return envelopeCodec[User]{
		single: func(data []byte) (*User, error) {
			var env userSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[User], error) {
			var env userPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[User]{Total: int(env.Total), Items: []User(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[User], batchMeta, error) {
			var env userBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// roleSingleEnvelope models the Mautic single-entity response for [Role].
type roleSingleEnvelope struct {
	// Item holds the decoded [Role] under "role".
	Item *Role `json:"role"`
}

// rolePageEnvelope models the Mautic list response for [Role].
type rolePageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "roles".
	Items ListMap[Role] `json:"roles"`
}

// roleBatchEnvelope models the Mautic batch response for [Role].
type roleBatchEnvelope struct {
	// Items holds the decoded batch items under "roles".
	Items ListMap[Role] `json:"roles"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// roleCodec returns the typed [envelopeCodec] for [Role].
func roleCodec() envelopeCodec[Role] {
	return envelopeCodec[Role]{
		single: func(data []byte) (*Role, error) {
			var env roleSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Role], error) {
			var env rolePageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Role]{Total: int(env.Total), Items: []Role(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Role], batchMeta, error) {
			var env roleBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// marketingMessageSingleEnvelope models the Mautic single-entity response for [MarketingMessage].
type marketingMessageSingleEnvelope struct {
	// Item holds the decoded [MarketingMessage] under "message".
	Item *MarketingMessage `json:"message"`
}

// marketingMessagePageEnvelope models the Mautic list response for [MarketingMessage].
type marketingMessagePageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "messages".
	Items ListMap[MarketingMessage] `json:"messages"`
}

// marketingMessageBatchEnvelope models the Mautic batch response for [MarketingMessage].
type marketingMessageBatchEnvelope struct {
	// Items holds the decoded batch items under "messages".
	Items ListMap[MarketingMessage] `json:"messages"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// marketingMessageCodec returns the typed [envelopeCodec] for [MarketingMessage].
func marketingMessageCodec() envelopeCodec[MarketingMessage] {
	return envelopeCodec[MarketingMessage]{
		single: func(data []byte) (*MarketingMessage, error) {
			var env marketingMessageSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[MarketingMessage], error) {
			var env marketingMessagePageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[MarketingMessage]{Total: int(env.Total), Items: []MarketingMessage(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[MarketingMessage], batchMeta, error) {
			var env marketingMessageBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// notificationSingleEnvelope models the Mautic single-entity response for [Notification].
type notificationSingleEnvelope struct {
	// Item holds the decoded [Notification] under "notification".
	Item *Notification `json:"notification"`
}

// notificationPageEnvelope models the Mautic list response for [Notification].
type notificationPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "notifications".
	Items ListMap[Notification] `json:"notifications"`
}

// notificationBatchEnvelope models the Mautic batch response for [Notification].
type notificationBatchEnvelope struct {
	// Items holds the decoded batch items under "notifications".
	Items ListMap[Notification] `json:"notifications"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// notificationCodec returns the typed [envelopeCodec] for [Notification].
func notificationCodec() envelopeCodec[Notification] {
	return envelopeCodec[Notification]{
		single: func(data []byte) (*Notification, error) {
			var env notificationSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Notification], error) {
			var env notificationPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Notification]{Total: int(env.Total), Items: []Notification(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Notification], batchMeta, error) {
			var env notificationBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// focusItemSingleEnvelope models the Mautic single-entity response for [FocusItem].
type focusItemSingleEnvelope struct {
	// Item holds the decoded [FocusItem] under "focus".
	Item *FocusItem `json:"focus"`
}

// focusItemPageEnvelope models the Mautic list response for [FocusItem].
type focusItemPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "focus".
	Items ListMap[FocusItem] `json:"focus"`
}

// focusItemBatchEnvelope models the Mautic batch response for [FocusItem].
type focusItemBatchEnvelope struct {
	// Items holds the decoded batch items under "focus".
	Items ListMap[FocusItem] `json:"focus"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// focusItemCodec returns the typed [envelopeCodec] for [FocusItem].
func focusItemCodec() envelopeCodec[FocusItem] {
	return envelopeCodec[FocusItem]{
		single: func(data []byte) (*FocusItem, error) {
			var env focusItemSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[FocusItem], error) {
			var env focusItemPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[FocusItem]{Total: int(env.Total), Items: []FocusItem(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[FocusItem], batchMeta, error) {
			var env focusItemBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// tweetSingleEnvelope models the Mautic single-entity response for [Tweet].
type tweetSingleEnvelope struct {
	// Item holds the decoded [Tweet] under "tweet".
	Item *Tweet `json:"tweet"`
}

// tweetPageEnvelope models the Mautic list response for [Tweet].
type tweetPageEnvelope struct {
	// Total is the total item count reported by Mautic.
	Total FlexInt `json:"total"`
	// Items holds the decoded page items under "tweets".
	Items ListMap[Tweet] `json:"tweets"`
}

// tweetBatchEnvelope models the Mautic batch response for [Tweet].
type tweetBatchEnvelope struct {
	// Items holds the decoded batch items under "tweets".
	Items ListMap[Tweet] `json:"tweets"`
	// batchMeta holds per-item statusCodes and errors.
	batchMeta
}

// tweetCodec returns the typed [envelopeCodec] for [Tweet].
func tweetCodec() envelopeCodec[Tweet] {
	return envelopeCodec[Tweet]{
		single: func(data []byte) (*Tweet, error) {
			var env tweetSingleEnvelope
			err := json.Unmarshal(data, &env)
			return env.Item, err
		},
		page: func(data []byte) (Page[Tweet], error) {
			var env tweetPageEnvelope
			err := json.Unmarshal(data, &env)
			return Page[Tweet]{Total: int(env.Total), Items: []Tweet(env.Items)}, err
		},
		batch: func(data []byte) (ListMap[Tweet], batchMeta, error) {
			var env tweetBatchEnvelope
			err := json.Unmarshal(data, &env)
			return env.Items, env.batchMeta, err
		},
	}
}

// pointGroupScoreSingleEnvelope models the single groupScore response.
type pointGroupScoreSingleEnvelope struct {
	// GroupScore holds the decoded [PointGroupScore].
	GroupScore *PointGroupScore `json:"groupScore"`
}

// pointGroupScoresPageEnvelope models the groupScores list response.
type pointGroupScoresPageEnvelope struct {
	// Total is the total item count.
	Total FlexInt `json:"total"`
	// GroupScores holds the list of point group scores.
	GroupScores ListMap[PointGroupScore] `json:"groupScores"`
}

// formSubmissionSingleEnvelope models the single submission response.
type formSubmissionSingleEnvelope struct {
	// Submission holds the decoded [FormSubmission].
	Submission *FormSubmission `json:"submission"`
}

// formSubmissionsPageEnvelope models the submissions list response.
type formSubmissionsPageEnvelope struct {
	// Total is the total item count.
	Total FlexInt `json:"total"`
	// Submissions holds the list of form submissions.
	Submissions ListMap[FormSubmission] `json:"submissions"`
}
