package mux

import "time"

type CreateTranscriptionVocabularyRequest struct {
	Name *string `json:"name,omitempty"`
	Phrases []TranscriptionVocabularyPhrase `json:"phrases"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type UpdateTranscriptionVocabularyRequest struct {
	Name *string `json:"name,omitempty"`
	Phrases []TranscriptionVocabularyPhrase `json:"phrases"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type TranscriptionVocabularyPhrase string

type TranscriptionVocabulary struct {
	Id string `json:"id"`
	Name *string `json:"name,omitempty"`
	Phrases []TranscriptionVocabularyPhrase `json:"phrases,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type TranscriptionVocabularyResponse struct {
	Data TranscriptionVocabulary `json:"data"`
}

type ListTranscriptionVocabulariesResponse struct {
	Data []TranscriptionVocabulary `json:"data,omitempty"`
}

type AssetResponse struct {
	Data Asset `json:"data"`
}

type AssetMetadata struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type AssetProgressState string

const (
	AssetProgressStateIngesting AssetProgressState = "ingesting"
	AssetProgressStateTranscoding AssetProgressState = "transcoding"
	AssetProgressStateCompleted AssetProgressState = "completed"
	AssetProgressStateLive AssetProgressState = "live"
	AssetProgressStateErrored AssetProgressState = "errored"
)

type AssetProgress struct {
	State AssetProgressState `json:"state"`
	Progress float64 `json:"progress"`
}

type AssetShotsStatus string

const (
	AssetShotsStatusPending AssetShotsStatus = "pending"
	AssetShotsStatusCompleted AssetShotsStatus = "completed"
	AssetShotsStatusErrored AssetShotsStatus = "errored"
	AssetShotsStatusSkipped AssetShotsStatus = "skipped"
	AssetShotsStatusDeleted AssetShotsStatus = "deleted"
)

type AssetShotsErrors struct {
	Type *string `json:"type,omitempty"`
	Messages []string `json:"messages,omitempty"`
}

type AssetShots struct {
	Status AssetShotsStatus `json:"status"`
	ShotsManifestUrl *string `json:"shots_manifest_url,omitempty"`
	Errors *AssetShotsErrors `json:"errors,omitempty"`
}

type AssetOptionsMp4Support string

const (
	AssetOptionsMp4SupportNone AssetOptionsMp4Support = "none"
	AssetOptionsMp4SupportStandard AssetOptionsMp4Support = "standard"
	AssetOptionsMp4SupportCapped1080p AssetOptionsMp4Support = "capped-1080p"
	AssetOptionsMp4SupportAudioOnly AssetOptionsMp4Support = "audio-only"
	AssetOptionsMp4SupportAudioOnlyCapped1080p AssetOptionsMp4Support = "audio-only,capped-1080p"
)

type AssetOptionsMasterAccess string

const (
	AssetOptionsMasterAccessNone AssetOptionsMasterAccess = "none"
	AssetOptionsMasterAccessTemporary AssetOptionsMasterAccess = "temporary"
)

type AssetOptionsMaxResolutionTier string

const (
	AssetOptionsMaxResolutionTier_1080p AssetOptionsMaxResolutionTier = "1080p"
	AssetOptionsMaxResolutionTier_1440p AssetOptionsMaxResolutionTier = "1440p"
	AssetOptionsMaxResolutionTier_2160p AssetOptionsMaxResolutionTier = "2160p"
)

type AssetOptionsEncodingTier string

const (
	AssetOptionsEncodingTierSmart AssetOptionsEncodingTier = "smart"
	AssetOptionsEncodingTierBaseline AssetOptionsEncodingTier = "baseline"
	AssetOptionsEncodingTierPremium AssetOptionsEncodingTier = "premium"
)

type AssetOptionsVideoQuality string

const (
	AssetOptionsVideoQualityBasic AssetOptionsVideoQuality = "basic"
	AssetOptionsVideoQualityPlus AssetOptionsVideoQuality = "plus"
	AssetOptionsVideoQualityPremium AssetOptionsVideoQuality = "premium"
)

type AssetOptions struct {
	Input []InputSettings `json:"input,omitempty"`
	Inputs []InputSettings `json:"inputs,omitempty"`
	PlaybackPolicy []PlaybackPolicy `json:"playback_policy,omitempty"`
	PlaybackPolicies []PlaybackPolicy `json:"playback_policies,omitempty"`
	AdvancedPlaybackPolicies []CreatePlaybackIDRequest `json:"advanced_playback_policies,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Mp4Support *AssetOptionsMp4Support `json:"mp4_support,omitempty"`
	NormalizeAudio *bool `json:"normalize_audio,omitempty"`
	MasterAccess *AssetOptionsMasterAccess `json:"master_access,omitempty"`
	Test *bool `json:"test,omitempty"`
	MaxResolutionTier *AssetOptionsMaxResolutionTier `json:"max_resolution_tier,omitempty"`
	EncodingTier *AssetOptionsEncodingTier `json:"encoding_tier,omitempty"`
	VideoQuality *AssetOptionsVideoQuality `json:"video_quality,omitempty"`
	StaticRenditions []CreateStaticRenditionRequest `json:"static_renditions,omitempty"`
	Meta *AssetMetadata `json:"meta,omitempty"`
	CopyOverlays *bool `json:"copy_overlays,omitempty"`
	Directives []AssetDirective `json:"directives,omitempty"`
	GenerateShots *bool `json:"generate_shots,omitempty"`
}

type UpdateLiveStreamNewAssetSettingsMp4Support string

const (
	UpdateLiveStreamNewAssetSettingsMp4SupportNone UpdateLiveStreamNewAssetSettingsMp4Support = "none"
	UpdateLiveStreamNewAssetSettingsMp4SupportStandard UpdateLiveStreamNewAssetSettingsMp4Support = "standard"
	UpdateLiveStreamNewAssetSettingsMp4SupportCapped1080p UpdateLiveStreamNewAssetSettingsMp4Support = "capped-1080p"
	UpdateLiveStreamNewAssetSettingsMp4SupportAudioOnly UpdateLiveStreamNewAssetSettingsMp4Support = "audio-only"
	UpdateLiveStreamNewAssetSettingsMp4SupportAudioOnlyCapped1080p UpdateLiveStreamNewAssetSettingsMp4Support = "audio-only,capped-1080p"
)

type UpdateLiveStreamNewAssetSettingsMasterAccess string

const (
	UpdateLiveStreamNewAssetSettingsMasterAccessTemporary UpdateLiveStreamNewAssetSettingsMasterAccess = "temporary"
	UpdateLiveStreamNewAssetSettingsMasterAccessNone UpdateLiveStreamNewAssetSettingsMasterAccess = "none"
)

type UpdateLiveStreamNewAssetSettingsVideoQuality string

const (
	UpdateLiveStreamNewAssetSettingsVideoQualityPlus UpdateLiveStreamNewAssetSettingsVideoQuality = "plus"
	UpdateLiveStreamNewAssetSettingsVideoQualityPremium UpdateLiveStreamNewAssetSettingsVideoQuality = "premium"
)

type UpdateLiveStreamNewAssetSettings struct {
	Mp4Support *UpdateLiveStreamNewAssetSettingsMp4Support `json:"mp4_support,omitempty"`
	MasterAccess *UpdateLiveStreamNewAssetSettingsMasterAccess `json:"master_access,omitempty"`
	VideoQuality *UpdateLiveStreamNewAssetSettingsVideoQuality `json:"video_quality,omitempty"`
	Meta *AssetMetadata `json:"meta,omitempty"`
}

type CreateAssetRequest any

type CreateLiveStreamRequestLatencyMode string

const (
	CreateLiveStreamRequestLatencyModeLow CreateLiveStreamRequestLatencyMode = "low"
	CreateLiveStreamRequestLatencyModeReduced CreateLiveStreamRequestLatencyMode = "reduced"
	CreateLiveStreamRequestLatencyModeStandard CreateLiveStreamRequestLatencyMode = "standard"
)

type CreateLiveStreamRequest struct {
	PlaybackPolicy []PlaybackPolicy `json:"playback_policy,omitempty"`
	PlaybackPolicies []PlaybackPolicy `json:"playback_policies,omitempty"`
	AdvancedPlaybackPolicies []CreatePlaybackIDRequest `json:"advanced_playback_policies,omitempty"`
	NewAssetSettings *AssetOptions `json:"new_asset_settings,omitempty"`
	ReconnectWindow *float32 `json:"reconnect_window,omitempty"`
	UseSlateForStandardLatency *bool `json:"use_slate_for_standard_latency,omitempty"`
	ReconnectSlateUrl *string `json:"reconnect_slate_url,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	AudioOnly *bool `json:"audio_only,omitempty"`
	EmbeddedSubtitles []LiveStreamEmbeddedSubtitleRequest `json:"embedded_subtitles,omitempty"`
	GeneratedSubtitles []LiveStreamGeneratedSubtitleRequest `json:"generated_subtitles,omitempty"`
	ReducedLatency *bool `json:"reduced_latency,omitempty"`
	LowLatency *bool `json:"low_latency,omitempty"`
	LatencyMode *CreateLiveStreamRequestLatencyMode `json:"latency_mode,omitempty"`
	Test *bool `json:"test,omitempty"`
	SimulcastTargets []CreateSimulcastTargetRequest `json:"simulcast_targets,omitempty"`
	MaxContinuousDuration *MaxContinuousDuration `json:"max_continuous_duration,omitempty"`
	Meta *LiveStreamMetadata `json:"meta,omitempty"`
}

type CreatePlaybackIDRequest struct {
	Policy *PlaybackPolicy `json:"policy,omitempty"`
	DrmConfigurationId *string `json:"drm_configuration_id,omitempty"`
}

type CreatePlaybackIDResponse struct {
	Data PlaybackID `json:"data"`
}

type CreateUploadRequest struct {
	Timeout *int32 `json:"timeout,omitempty"`
	CorsOrigin string `json:"cors_origin"`
	NewAssetSettings *AssetOptions `json:"new_asset_settings,omitempty"`
	Test *bool `json:"test,omitempty"`
}

type GetAssetInputInfoResponse struct {
	Data []InputInfo `json:"data"`
}

type GetAssetPlaybackIDResponse struct {
	Data PlaybackID `json:"data"`
}

type GetLiveStreamPlaybackIDResponse struct {
	Data PlaybackID `json:"data"`
}

type ListAssetsResponse struct {
	NextCursor string `json:"next_cursor"`
	Data []Asset `json:"data"`
}

type ListLiveStreamsResponse struct {
	Data []LiveStream `json:"data"`
}

type ListSigningKeysResponse struct {
	Data []SigningKey `json:"data"`
}

type ListUploadsResponse struct {
	Data []Upload `json:"data"`
}

type LiveStreamResponse struct {
	Data LiveStream `json:"data"`
}

type SigningKeyResponse struct {
	Data SigningKey `json:"data"`
}

type SigningKeyCreateResponse struct {
	Data any `json:"data"`
}

type SignalLiveStreamCompleteResponse struct {
	Data map[string]any `json:"data"`
}

type DisableLiveStreamResponse struct {
	Data map[string]any `json:"data"`
}

type EnableLiveStreamResponse struct {
	Data map[string]any `json:"data"`
}

type UpdateAssetRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Meta *AssetMetadata `json:"meta,omitempty"`
}

type UpdateAssetMP4SupportRequestMp4Support string

const (
	UpdateAssetMP4SupportRequestMp4SupportStandard UpdateAssetMP4SupportRequestMp4Support = "standard"
	UpdateAssetMP4SupportRequestMp4SupportNone UpdateAssetMP4SupportRequestMp4Support = "none"
	UpdateAssetMP4SupportRequestMp4SupportCapped1080p UpdateAssetMP4SupportRequestMp4Support = "capped-1080p"
	UpdateAssetMP4SupportRequestMp4SupportAudioOnly UpdateAssetMP4SupportRequestMp4Support = "audio-only"
	UpdateAssetMP4SupportRequestMp4SupportAudioOnlyCapped1080p UpdateAssetMP4SupportRequestMp4Support = "audio-only,capped-1080p"
)

type UpdateAssetMP4SupportRequest struct {
	Mp4Support UpdateAssetMP4SupportRequestMp4Support `json:"mp4_support"`
}

type UpdateAssetMasterAccessRequestMasterAccess string

const (
	UpdateAssetMasterAccessRequestMasterAccessTemporary UpdateAssetMasterAccessRequestMasterAccess = "temporary"
	UpdateAssetMasterAccessRequestMasterAccessNone UpdateAssetMasterAccessRequestMasterAccess = "none"
)

type UpdateAssetMasterAccessRequest struct {
	MasterAccess UpdateAssetMasterAccessRequestMasterAccess `json:"master_access"`
}

type UpdateLiveStreamEmbeddedSubtitlesRequest struct {
	EmbeddedSubtitles []LiveStreamEmbeddedSubtitleRequest `json:"embedded_subtitles,omitempty"`
}

type UpdateLiveStreamGeneratedSubtitlesRequest struct {
	GeneratedSubtitles []LiveStreamGeneratedSubtitleRequest `json:"generated_subtitles,omitempty"`
}

type UpdateLiveStreamRequestLatencyMode string

const (
	UpdateLiveStreamRequestLatencyModeLow UpdateLiveStreamRequestLatencyMode = "low"
	UpdateLiveStreamRequestLatencyModeReduced UpdateLiveStreamRequestLatencyMode = "reduced"
	UpdateLiveStreamRequestLatencyModeStandard UpdateLiveStreamRequestLatencyMode = "standard"
)

type UpdateLiveStreamRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	LatencyMode *UpdateLiveStreamRequestLatencyMode `json:"latency_mode,omitempty"`
	ReconnectWindow *float32 `json:"reconnect_window,omitempty"`
	UseSlateForStandardLatency *bool `json:"use_slate_for_standard_latency,omitempty"`
	ReconnectSlateUrl *string `json:"reconnect_slate_url,omitempty"`
	MaxContinuousDuration *MaxContinuousDuration `json:"max_continuous_duration,omitempty"`
	NewAssetSettings *UpdateLiveStreamNewAssetSettings `json:"new_asset_settings,omitempty"`
	Meta *LiveStreamMetadata `json:"meta,omitempty"`
}

type UploadResponse struct {
	Data Upload `json:"data"`
}

type CreatePlaybackRestrictionRequest struct {
	Referrer ReferrerDomainRestrictionRequest `json:"referrer"`
	UserAgent UserAgentRestrictionRequest `json:"user_agent"`
}

type PlaybackRestrictionResponse struct {
	Data PlaybackRestriction `json:"data"`
}

type ListPlaybackRestrictionsResponse struct {
	Data []PlaybackRestriction `json:"data"`
}

type UpdateReferrerDomainRestrictionRequest struct {
	AllowedDomains []string `json:"allowed_domains"`
	AllowNoReferrer *bool `json:"allow_no_referrer,omitempty"`
}

type UpdateUserAgentRestrictionRequest struct {
	AllowNoUserAgent bool `json:"allow_no_user_agent"`
	AllowHighRiskUserAgent bool `json:"allow_high_risk_user_agent"`
}

type SimulcastTargetResponse struct {
	Data SimulcastTarget `json:"data"`
}

type CreateSimulcastTargetRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	StreamKey *string `json:"stream_key,omitempty"`
	Url string `json:"url"`
}

type CreateStaticRenditionRequestResolution string

const (
	CreateStaticRenditionRequestResolutionHighest CreateStaticRenditionRequestResolution = "highest"
	CreateStaticRenditionRequestResolutionAudioOnly CreateStaticRenditionRequestResolution = "audio-only"
	CreateStaticRenditionRequestResolution_2160p CreateStaticRenditionRequestResolution = "2160p"
	CreateStaticRenditionRequestResolution_1440p CreateStaticRenditionRequestResolution = "1440p"
	CreateStaticRenditionRequestResolution_1080p CreateStaticRenditionRequestResolution = "1080p"
	CreateStaticRenditionRequestResolution_720p CreateStaticRenditionRequestResolution = "720p"
	CreateStaticRenditionRequestResolution_540p CreateStaticRenditionRequestResolution = "540p"
	CreateStaticRenditionRequestResolution_480p CreateStaticRenditionRequestResolution = "480p"
	CreateStaticRenditionRequestResolution_360p CreateStaticRenditionRequestResolution = "360p"
	CreateStaticRenditionRequestResolution_270p CreateStaticRenditionRequestResolution = "270p"
)

type CreateStaticRenditionRequest struct {
	Resolution CreateStaticRenditionRequestResolution `json:"resolution"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type CreateStaticRenditionResponse struct {
	Data StaticRendition `json:"data"`
}

type UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest struct {
	StaticRenditions []CreateStaticRenditionRequest `json:"static_renditions"`
}

type CreateTrackRequestType string

const (
	CreateTrackRequestTypeText CreateTrackRequestType = "text"
	CreateTrackRequestTypeAudio CreateTrackRequestType = "audio"
)

type CreateTrackRequestTextType string

const (
	CreateTrackRequestTextTypeSubtitles CreateTrackRequestTextType = "subtitles"
)

type CreateTrackRequest struct {
	Url string `json:"url"`
	Type CreateTrackRequestType `json:"type"`
	TextType *CreateTrackRequestTextType `json:"text_type,omitempty"`
	LanguageCode string `json:"language_code"`
	Name *string `json:"name,omitempty"`
	ClosedCaptions *bool `json:"closed_captions,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type CreateTrackResponse struct {
	Data Track `json:"data"`
}

type GenerateTrackSubtitlesResponse struct {
	Data []Track `json:"data"`
}

type UpdateAssetTrackRequest struct {
	LanguageCode *string `json:"language_code,omitempty"`
	Name *string `json:"name,omitempty"`
	ClosedCaptions *bool `json:"closed_captions,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type UpdateAssetTrackResponse struct {
	Data Track `json:"data"`
}

type GenerateTrackSubtitlesRequest struct {
	GeneratedSubtitles []AssetGeneratedSubtitleSettings `json:"generated_subtitles"`
}

type GetAssetOrLiveStreamIdResponseDataObjectType string

const (
	GetAssetOrLiveStreamIdResponseDataObjectTypeAsset GetAssetOrLiveStreamIdResponseDataObjectType = "asset"
	GetAssetOrLiveStreamIdResponseDataObjectTypeLiveStream GetAssetOrLiveStreamIdResponseDataObjectType = "live_stream"
)

type GetAssetOrLiveStreamIdResponseDataObject struct {
	Id string `json:"id"`
	Type GetAssetOrLiveStreamIdResponseDataObjectType `json:"type"`
}

type GetAssetOrLiveStreamIdResponseData struct {
	Id string `json:"id"`
	Policy PlaybackPolicy `json:"policy"`
	Object GetAssetOrLiveStreamIdResponseDataObject `json:"object"`
}

type GetAssetOrLiveStreamIdResponse struct {
	Data GetAssetOrLiveStreamIdResponseData `json:"data"`
}

type GenerateAssetShotsRequest map[string]any

type GenerateAssetShotsResponse struct {
	Data AssetShots `json:"data"`
}

type GetAssetShotsResponse struct {
	Data AssetShots `json:"data"`
}

type StaticRenditionName string

const (
	StaticRenditionNameLowMp4 StaticRenditionName = "low.mp4"
	StaticRenditionNameMediumMp4 StaticRenditionName = "medium.mp4"
	StaticRenditionNameHighMp4 StaticRenditionName = "high.mp4"
	StaticRenditionNameHighestMp4 StaticRenditionName = "highest.mp4"
	StaticRenditionNameAudioM4a StaticRenditionName = "audio.m4a"
	StaticRenditionNameCapped1080pMp4 StaticRenditionName = "capped-1080p.mp4"
	StaticRenditionName_2160pMp4 StaticRenditionName = "2160p.mp4"
	StaticRenditionName_1440pMp4 StaticRenditionName = "1440p.mp4"
	StaticRenditionName_1080pMp4 StaticRenditionName = "1080p.mp4"
	StaticRenditionName_720pMp4 StaticRenditionName = "720p.mp4"
	StaticRenditionName_540pMp4 StaticRenditionName = "540p.mp4"
	StaticRenditionName_480pMp4 StaticRenditionName = "480p.mp4"
	StaticRenditionName_360pMp4 StaticRenditionName = "360p.mp4"
	StaticRenditionName_270pMp4 StaticRenditionName = "270p.mp4"
)

type StaticRenditionExt string

const (
	StaticRenditionExtMp4 StaticRenditionExt = "mp4"
	StaticRenditionExtM4a StaticRenditionExt = "m4a"
)

type StaticRenditionType string

const (
	StaticRenditionTypeStandard StaticRenditionType = "standard"
	StaticRenditionTypeAdvanced StaticRenditionType = "advanced"
)

type StaticRenditionStatus string

const (
	StaticRenditionStatusReady StaticRenditionStatus = "ready"
	StaticRenditionStatusPreparing StaticRenditionStatus = "preparing"
	StaticRenditionStatusSkipped StaticRenditionStatus = "skipped"
	StaticRenditionStatusErrored StaticRenditionStatus = "errored"
)

type StaticRenditionResolutionTier string

const (
	StaticRenditionResolutionTier_2160p StaticRenditionResolutionTier = "2160p"
	StaticRenditionResolutionTier_1440p StaticRenditionResolutionTier = "1440p"
	StaticRenditionResolutionTier_1080p StaticRenditionResolutionTier = "1080p"
	StaticRenditionResolutionTier_720p StaticRenditionResolutionTier = "720p"
	StaticRenditionResolutionTierAudioOnly StaticRenditionResolutionTier = "audio-only"
)

type StaticRenditionResolution string

const (
	StaticRenditionResolutionHighest StaticRenditionResolution = "highest"
	StaticRenditionResolutionAudioOnly StaticRenditionResolution = "audio-only"
	StaticRenditionResolution_2160p StaticRenditionResolution = "2160p"
	StaticRenditionResolution_1440p StaticRenditionResolution = "1440p"
	StaticRenditionResolution_1080p StaticRenditionResolution = "1080p"
	StaticRenditionResolution_720p StaticRenditionResolution = "720p"
	StaticRenditionResolution_540p StaticRenditionResolution = "540p"
	StaticRenditionResolution_480p StaticRenditionResolution = "480p"
	StaticRenditionResolution_360p StaticRenditionResolution = "360p"
	StaticRenditionResolution_270p StaticRenditionResolution = "270p"
)

type StaticRendition struct {
	Name *StaticRenditionName `json:"name,omitempty"`
	Ext *StaticRenditionExt `json:"ext,omitempty"`
	Height *int32 `json:"height,omitempty"`
	Width *int32 `json:"width,omitempty"`
	Bitrate *int64 `json:"bitrate,omitempty"`
	Filesize *string `json:"filesize,omitempty"`
	Type *StaticRenditionType `json:"type,omitempty"`
	Status *StaticRenditionStatus `json:"status,omitempty"`
	ResolutionTier *StaticRenditionResolutionTier `json:"resolution_tier,omitempty"`
	Resolution *StaticRenditionResolution `json:"resolution,omitempty"`
	Id *string `json:"id,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type AssetStatus string

const (
	AssetStatusPreparing AssetStatus = "preparing"
	AssetStatusReady AssetStatus = "ready"
	AssetStatusErrored AssetStatus = "errored"
)

type AssetMaxStoredResolution string

const (
	AssetMaxStoredResolutionAudioOnly AssetMaxStoredResolution = "Audio only"
	AssetMaxStoredResolutionSD AssetMaxStoredResolution = "SD"
	AssetMaxStoredResolutionHD AssetMaxStoredResolution = "HD"
	AssetMaxStoredResolutionFHD AssetMaxStoredResolution = "FHD"
	AssetMaxStoredResolutionUHD AssetMaxStoredResolution = "UHD"
)

type AssetResolutionTier string

const (
	AssetResolutionTierAudioOnly AssetResolutionTier = "audio-only"
	AssetResolutionTier_720p AssetResolutionTier = "720p"
	AssetResolutionTier_1080p AssetResolutionTier = "1080p"
	AssetResolutionTier_1440p AssetResolutionTier = "1440p"
	AssetResolutionTier_2160p AssetResolutionTier = "2160p"
)

type AssetMaxResolutionTier string

const (
	AssetMaxResolutionTier_1080p AssetMaxResolutionTier = "1080p"
	AssetMaxResolutionTier_1440p AssetMaxResolutionTier = "1440p"
	AssetMaxResolutionTier_2160p AssetMaxResolutionTier = "2160p"
)

type AssetEncodingTier string

const (
	AssetEncodingTierSmart AssetEncodingTier = "smart"
	AssetEncodingTierBaseline AssetEncodingTier = "baseline"
	AssetEncodingTierPremium AssetEncodingTier = "premium"
)

type AssetVideoQuality string

const (
	AssetVideoQualityBasic AssetVideoQuality = "basic"
	AssetVideoQualityPlus AssetVideoQuality = "plus"
	AssetVideoQualityPremium AssetVideoQuality = "premium"
)

type AssetErrors struct {
	Type *string `json:"type,omitempty"`
	Messages []string `json:"messages,omitempty"`
}

type AssetMasterStatus string

const (
	AssetMasterStatusReady AssetMasterStatus = "ready"
	AssetMasterStatusPreparing AssetMasterStatus = "preparing"
	AssetMasterStatusErrored AssetMasterStatus = "errored"
)

type AssetMaster struct {
	Status *AssetMasterStatus `json:"status,omitempty"`
	Url *string `json:"url,omitempty"`
}

type AssetMasterAccess string

const (
	AssetMasterAccessTemporary AssetMasterAccess = "temporary"
	AssetMasterAccessNone AssetMasterAccess = "none"
)

type AssetMp4Support string

const (
	AssetMp4SupportStandard AssetMp4Support = "standard"
	AssetMp4SupportNone AssetMp4Support = "none"
	AssetMp4SupportCapped1080p AssetMp4Support = "capped-1080p"
	AssetMp4SupportAudioOnly AssetMp4Support = "audio-only"
	AssetMp4SupportAudioOnlyCapped1080p AssetMp4Support = "audio-only,capped-1080p"
)

type AssetStaticRenditionsStatus string

const (
	AssetStaticRenditionsStatusReady AssetStaticRenditionsStatus = "ready"
	AssetStaticRenditionsStatusPreparing AssetStaticRenditionsStatus = "preparing"
	AssetStaticRenditionsStatusDisabled AssetStaticRenditionsStatus = "disabled"
	AssetStaticRenditionsStatusErrored AssetStaticRenditionsStatus = "errored"
)

type AssetStaticRenditions struct {
	Status *AssetStaticRenditionsStatus `json:"status,omitempty"`
	Files []StaticRendition `json:"files,omitempty"`
}

type AssetRecordingTimesType string

const (
	AssetRecordingTimesTypeContent AssetRecordingTimesType = "content"
	AssetRecordingTimesTypeSlate AssetRecordingTimesType = "slate"
)

type AssetRecordingTimes struct {
	StartedAt *time.Time `json:"started_at,omitempty"`
	Duration *float64 `json:"duration,omitempty"`
	Type *AssetRecordingTimesType `json:"type,omitempty"`
}

type AssetNonStandardInputReasonsVideoGopSize string

const (
	AssetNonStandardInputReasonsVideoGopSizeHigh AssetNonStandardInputReasonsVideoGopSize = "high"
)

type AssetNonStandardInputReasonsVideoBitrate string

const (
	AssetNonStandardInputReasonsVideoBitrateHigh AssetNonStandardInputReasonsVideoBitrate = "high"
)

type AssetNonStandardInputReasonsVideoEditList string

const (
	AssetNonStandardInputReasonsVideoEditListNonStandard AssetNonStandardInputReasonsVideoEditList = "non-standard"
)

type AssetNonStandardInputReasonsAudioEditList string

const (
	AssetNonStandardInputReasonsAudioEditListNonStandard AssetNonStandardInputReasonsAudioEditList = "non-standard"
)

type AssetNonStandardInputReasonsUnexpectedMediaFileParameters string

const (
	AssetNonStandardInputReasonsUnexpectedMediaFileParametersNonStandard AssetNonStandardInputReasonsUnexpectedMediaFileParameters = "non-standard"
)

type AssetNonStandardInputReasons struct {
	VideoCodec *string `json:"video_codec,omitempty"`
	AudioCodec *string `json:"audio_codec,omitempty"`
	VideoGopSize *AssetNonStandardInputReasonsVideoGopSize `json:"video_gop_size,omitempty"`
	VideoFrameRate *string `json:"video_frame_rate,omitempty"`
	VideoResolution *string `json:"video_resolution,omitempty"`
	VideoBitrate *AssetNonStandardInputReasonsVideoBitrate `json:"video_bitrate,omitempty"`
	PixelAspectRatio *string `json:"pixel_aspect_ratio,omitempty"`
	VideoEditList *AssetNonStandardInputReasonsVideoEditList `json:"video_edit_list,omitempty"`
	AudioEditList *AssetNonStandardInputReasonsAudioEditList `json:"audio_edit_list,omitempty"`
	UnexpectedMediaFileParameters *AssetNonStandardInputReasonsUnexpectedMediaFileParameters `json:"unexpected_media_file_parameters,omitempty"`
	UnsupportedPixelFormat *string `json:"unsupported_pixel_format,omitempty"`
}

type AssetIngestType string

const (
	AssetIngestTypeOnDemandUrl AssetIngestType = "on_demand_url"
	AssetIngestTypeOnDemandDirectUpload AssetIngestType = "on_demand_direct_upload"
	AssetIngestTypeOnDemandClip AssetIngestType = "on_demand_clip"
	AssetIngestTypeLiveRtmp AssetIngestType = "live_rtmp"
	AssetIngestTypeLiveSrt AssetIngestType = "live_srt"
)

type Asset struct {
	Id string `json:"id"`
	CreatedAt string `json:"created_at"`
	Status AssetStatus `json:"status"`
	Duration *float64 `json:"duration,omitempty"`
	MaxStoredResolution *AssetMaxStoredResolution `json:"max_stored_resolution,omitempty"`
	ResolutionTier *AssetResolutionTier `json:"resolution_tier,omitempty"`
	MaxResolutionTier AssetMaxResolutionTier `json:"max_resolution_tier"`
	EncodingTier AssetEncodingTier `json:"encoding_tier"`
	VideoQuality *AssetVideoQuality `json:"video_quality,omitempty"`
	MaxStoredFrameRate *float64 `json:"max_stored_frame_rate,omitempty"`
	AspectRatio *string `json:"aspect_ratio,omitempty"`
	PlaybackIds []PlaybackID `json:"playback_ids,omitempty"`
	Tracks []Track `json:"tracks,omitempty"`
	Errors *AssetErrors `json:"errors,omitempty"`
	UploadId *string `json:"upload_id,omitempty"`
	IsLive *bool `json:"is_live,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	LiveStreamId *string `json:"live_stream_id,omitempty"`
	Master *AssetMaster `json:"master,omitempty"`
	MasterAccess AssetMasterAccess `json:"master_access"`
	Mp4Support *AssetMp4Support `json:"mp4_support,omitempty"`
	SourceAssetId *string `json:"source_asset_id,omitempty"`
	NormalizeAudio *bool `json:"normalize_audio,omitempty"`
	StaticRenditions *AssetStaticRenditions `json:"static_renditions,omitempty"`
	RecordingTimes []AssetRecordingTimes `json:"recording_times,omitempty"`
	NonStandardInputReasons *AssetNonStandardInputReasons `json:"non_standard_input_reasons,omitempty"`
	Test *bool `json:"test,omitempty"`
	IngestType *AssetIngestType `json:"ingest_type,omitempty"`
	Meta *AssetMetadata `json:"meta,omitempty"`
	Progress AssetProgress `json:"progress"`
	Directives []AssetDirective `json:"directives,omitempty"`
	GenerateShots *bool `json:"generate_shots,omitempty"`
	Shots *AssetShots `json:"shots,omitempty"`
}

type InputSettingsOverlaySettingsVerticalAlign string

const (
	InputSettingsOverlaySettingsVerticalAlignTop InputSettingsOverlaySettingsVerticalAlign = "top"
	InputSettingsOverlaySettingsVerticalAlignMiddle InputSettingsOverlaySettingsVerticalAlign = "middle"
	InputSettingsOverlaySettingsVerticalAlignBottom InputSettingsOverlaySettingsVerticalAlign = "bottom"
)

type InputSettingsOverlaySettingsHorizontalAlign string

const (
	InputSettingsOverlaySettingsHorizontalAlignLeft InputSettingsOverlaySettingsHorizontalAlign = "left"
	InputSettingsOverlaySettingsHorizontalAlignCenter InputSettingsOverlaySettingsHorizontalAlign = "center"
	InputSettingsOverlaySettingsHorizontalAlignRight InputSettingsOverlaySettingsHorizontalAlign = "right"
)

type InputSettingsOverlaySettings struct {
	VerticalAlign *InputSettingsOverlaySettingsVerticalAlign `json:"vertical_align,omitempty"`
	VerticalMargin *string `json:"vertical_margin,omitempty"`
	HorizontalAlign *InputSettingsOverlaySettingsHorizontalAlign `json:"horizontal_align,omitempty"`
	HorizontalMargin *string `json:"horizontal_margin,omitempty"`
	Width *string `json:"width,omitempty"`
	Height *string `json:"height,omitempty"`
	Opacity *string `json:"opacity,omitempty"`
}

type InputSettingsType string

const (
	InputSettingsTypeVideo InputSettingsType = "video"
	InputSettingsTypeAudio InputSettingsType = "audio"
	InputSettingsTypeText InputSettingsType = "text"
)

type InputSettingsTextType string

const (
	InputSettingsTextTypeSubtitles InputSettingsTextType = "subtitles"
)

type InputSettings struct {
	Url *string `json:"url,omitempty"`
	OverlaySettings *InputSettingsOverlaySettings `json:"overlay_settings,omitempty"`
	GeneratedSubtitles []AssetGeneratedSubtitleSettings `json:"generated_subtitles,omitempty"`
	StartTime *float64 `json:"start_time,omitempty"`
	EndTime *float64 `json:"end_time,omitempty"`
	Type *InputSettingsType `json:"type,omitempty"`
	TextType *InputSettingsTextType `json:"text_type,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	Name *string `json:"name,omitempty"`
	ClosedCaptions *bool `json:"closed_captions,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type InputTrack struct {
	Type string `json:"type"`
	Duration *float64 `json:"duration,omitempty"`
	Encoding *string `json:"encoding,omitempty"`
	Width *int64 `json:"width,omitempty"`
	Height *int64 `json:"height,omitempty"`
	FrameRate *float64 `json:"frame_rate,omitempty"`
	SampleRate *int64 `json:"sample_rate,omitempty"`
	SampleSize *int64 `json:"sample_size,omitempty"`
	Channels *int64 `json:"channels,omitempty"`
}

type InputFile struct {
	ContainerFormat *string `json:"container_format,omitempty"`
	Tracks []InputTrack `json:"tracks,omitempty"`
}

type InputInfo struct {
	Settings *InputSettings `json:"settings,omitempty"`
	File *InputFile `json:"file,omitempty"`
}

type LiveStreamEmbeddedSubtitleSettingsLanguageChannel string

const (
	LiveStreamEmbeddedSubtitleSettingsLanguageChannelCc1 LiveStreamEmbeddedSubtitleSettingsLanguageChannel = "cc1"
	LiveStreamEmbeddedSubtitleSettingsLanguageChannelCc2 LiveStreamEmbeddedSubtitleSettingsLanguageChannel = "cc2"
	LiveStreamEmbeddedSubtitleSettingsLanguageChannelCc3 LiveStreamEmbeddedSubtitleSettingsLanguageChannel = "cc3"
	LiveStreamEmbeddedSubtitleSettingsLanguageChannelCc4 LiveStreamEmbeddedSubtitleSettingsLanguageChannel = "cc4"
)

type LiveStreamEmbeddedSubtitleSettings struct {
	Name string `json:"name"`
	Passthrough *string `json:"passthrough,omitempty"`
	LanguageCode string `json:"language_code"`
	LanguageChannel LiveStreamEmbeddedSubtitleSettingsLanguageChannel `json:"language_channel"`
}

type LiveStreamEmbeddedSubtitleRequestLanguageChannel string

const (
	LiveStreamEmbeddedSubtitleRequestLanguageChannelCc1 LiveStreamEmbeddedSubtitleRequestLanguageChannel = "cc1"
	LiveStreamEmbeddedSubtitleRequestLanguageChannelCc2 LiveStreamEmbeddedSubtitleRequestLanguageChannel = "cc2"
	LiveStreamEmbeddedSubtitleRequestLanguageChannelCc3 LiveStreamEmbeddedSubtitleRequestLanguageChannel = "cc3"
	LiveStreamEmbeddedSubtitleRequestLanguageChannelCc4 LiveStreamEmbeddedSubtitleRequestLanguageChannel = "cc4"
)

type LiveStreamEmbeddedSubtitleRequest struct {
	Name *string `json:"name,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	LanguageChannel *LiveStreamEmbeddedSubtitleRequestLanguageChannel `json:"language_channel,omitempty"`
}

type LiveStreamGeneratedSubtitleSettingsLanguageCode string

const (
	LiveStreamGeneratedSubtitleSettingsLanguageCodeEn LiveStreamGeneratedSubtitleSettingsLanguageCode = "en"
	LiveStreamGeneratedSubtitleSettingsLanguageCodeEnUS LiveStreamGeneratedSubtitleSettingsLanguageCode = "en-US"
	LiveStreamGeneratedSubtitleSettingsLanguageCodeEs LiveStreamGeneratedSubtitleSettingsLanguageCode = "es"
	LiveStreamGeneratedSubtitleSettingsLanguageCodeFr LiveStreamGeneratedSubtitleSettingsLanguageCode = "fr"
	LiveStreamGeneratedSubtitleSettingsLanguageCodeDe LiveStreamGeneratedSubtitleSettingsLanguageCode = "de"
	LiveStreamGeneratedSubtitleSettingsLanguageCodePt LiveStreamGeneratedSubtitleSettingsLanguageCode = "pt"
	LiveStreamGeneratedSubtitleSettingsLanguageCodeIt LiveStreamGeneratedSubtitleSettingsLanguageCode = "it"
)

type LiveStreamGeneratedSubtitleSettings struct {
	Name string `json:"name"`
	Passthrough *string `json:"passthrough,omitempty"`
	LanguageCode LiveStreamGeneratedSubtitleSettingsLanguageCode `json:"language_code"`
	TranscriptionVocabularyIds []string `json:"transcription_vocabulary_ids,omitempty"`
}

type LiveStreamGeneratedSubtitleRequestLanguageCode string

const (
	LiveStreamGeneratedSubtitleRequestLanguageCodeEn LiveStreamGeneratedSubtitleRequestLanguageCode = "en"
	LiveStreamGeneratedSubtitleRequestLanguageCodeEnUS LiveStreamGeneratedSubtitleRequestLanguageCode = "en-US"
	LiveStreamGeneratedSubtitleRequestLanguageCodeEs LiveStreamGeneratedSubtitleRequestLanguageCode = "es"
	LiveStreamGeneratedSubtitleRequestLanguageCodeFr LiveStreamGeneratedSubtitleRequestLanguageCode = "fr"
	LiveStreamGeneratedSubtitleRequestLanguageCodeDe LiveStreamGeneratedSubtitleRequestLanguageCode = "de"
	LiveStreamGeneratedSubtitleRequestLanguageCodePt LiveStreamGeneratedSubtitleRequestLanguageCode = "pt"
	LiveStreamGeneratedSubtitleRequestLanguageCodeIt LiveStreamGeneratedSubtitleRequestLanguageCode = "it"
)

type LiveStreamGeneratedSubtitleRequest struct {
	Name *string `json:"name,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	LanguageCode *LiveStreamGeneratedSubtitleRequestLanguageCode `json:"language_code,omitempty"`
	TranscriptionVocabularyIds []string `json:"transcription_vocabulary_ids,omitempty"`
}

type AssetGeneratedSubtitleSettingsLanguageCode string

const (
	AssetGeneratedSubtitleSettingsLanguageCodeEn AssetGeneratedSubtitleSettingsLanguageCode = "en"
	AssetGeneratedSubtitleSettingsLanguageCodeEs AssetGeneratedSubtitleSettingsLanguageCode = "es"
	AssetGeneratedSubtitleSettingsLanguageCodeIt AssetGeneratedSubtitleSettingsLanguageCode = "it"
	AssetGeneratedSubtitleSettingsLanguageCodePt AssetGeneratedSubtitleSettingsLanguageCode = "pt"
	AssetGeneratedSubtitleSettingsLanguageCodeDe AssetGeneratedSubtitleSettingsLanguageCode = "de"
	AssetGeneratedSubtitleSettingsLanguageCodeFr AssetGeneratedSubtitleSettingsLanguageCode = "fr"
	AssetGeneratedSubtitleSettingsLanguageCodePl AssetGeneratedSubtitleSettingsLanguageCode = "pl"
	AssetGeneratedSubtitleSettingsLanguageCodeRu AssetGeneratedSubtitleSettingsLanguageCode = "ru"
	AssetGeneratedSubtitleSettingsLanguageCodeNl AssetGeneratedSubtitleSettingsLanguageCode = "nl"
	AssetGeneratedSubtitleSettingsLanguageCodeCa AssetGeneratedSubtitleSettingsLanguageCode = "ca"
	AssetGeneratedSubtitleSettingsLanguageCodeTr AssetGeneratedSubtitleSettingsLanguageCode = "tr"
	AssetGeneratedSubtitleSettingsLanguageCodeSv AssetGeneratedSubtitleSettingsLanguageCode = "sv"
	AssetGeneratedSubtitleSettingsLanguageCodeUk AssetGeneratedSubtitleSettingsLanguageCode = "uk"
	AssetGeneratedSubtitleSettingsLanguageCodeNo AssetGeneratedSubtitleSettingsLanguageCode = "no"
	AssetGeneratedSubtitleSettingsLanguageCodeFi AssetGeneratedSubtitleSettingsLanguageCode = "fi"
	AssetGeneratedSubtitleSettingsLanguageCodeSk AssetGeneratedSubtitleSettingsLanguageCode = "sk"
	AssetGeneratedSubtitleSettingsLanguageCodeEl AssetGeneratedSubtitleSettingsLanguageCode = "el"
	AssetGeneratedSubtitleSettingsLanguageCodeCs AssetGeneratedSubtitleSettingsLanguageCode = "cs"
	AssetGeneratedSubtitleSettingsLanguageCodeHr AssetGeneratedSubtitleSettingsLanguageCode = "hr"
	AssetGeneratedSubtitleSettingsLanguageCodeDa AssetGeneratedSubtitleSettingsLanguageCode = "da"
	AssetGeneratedSubtitleSettingsLanguageCodeRo AssetGeneratedSubtitleSettingsLanguageCode = "ro"
	AssetGeneratedSubtitleSettingsLanguageCodeBg AssetGeneratedSubtitleSettingsLanguageCode = "bg"
	AssetGeneratedSubtitleSettingsLanguageCodeAuto AssetGeneratedSubtitleSettingsLanguageCode = "auto"
)

type AssetGeneratedSubtitleSettings struct {
	Name *string `json:"name,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	LanguageCode *AssetGeneratedSubtitleSettingsLanguageCode `json:"language_code,omitempty"`
}

type LiveStreamStatus string

const (
	LiveStreamStatusActive LiveStreamStatus = "active"
	LiveStreamStatusIdle LiveStreamStatus = "idle"
	LiveStreamStatusDisabled LiveStreamStatus = "disabled"
)

type LiveStreamLatencyMode string

const (
	LiveStreamLatencyModeLow LiveStreamLatencyMode = "low"
	LiveStreamLatencyModeReduced LiveStreamLatencyMode = "reduced"
	LiveStreamLatencyModeStandard LiveStreamLatencyMode = "standard"
)

type LiveStreamActiveIngestProtocol string

const (
	LiveStreamActiveIngestProtocolRtmp LiveStreamActiveIngestProtocol = "rtmp"
	LiveStreamActiveIngestProtocolSrt LiveStreamActiveIngestProtocol = "srt"
)

type LiveStream struct {
	Id string `json:"id"`
	CreatedAt string `json:"created_at"`
	StreamKey string `json:"stream_key"`
	ActiveAssetId *string `json:"active_asset_id,omitempty"`
	RecentAssetIds []string `json:"recent_asset_ids,omitempty"`
	Status LiveStreamStatus `json:"status"`
	PlaybackIds []PlaybackID `json:"playback_ids,omitempty"`
	NewAssetSettings *AssetOptions `json:"new_asset_settings,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	AudioOnly *bool `json:"audio_only,omitempty"`
	EmbeddedSubtitles []LiveStreamEmbeddedSubtitleSettings `json:"embedded_subtitles,omitempty"`
	GeneratedSubtitles []LiveStreamGeneratedSubtitleSettings `json:"generated_subtitles,omitempty"`
	ReconnectWindow *float32 `json:"reconnect_window,omitempty"`
	UseSlateForStandardLatency *bool `json:"use_slate_for_standard_latency,omitempty"`
	ReconnectSlateUrl *string `json:"reconnect_slate_url,omitempty"`
	ReducedLatency *bool `json:"reduced_latency,omitempty"`
	LowLatency *bool `json:"low_latency,omitempty"`
	SimulcastTargets []SimulcastTarget `json:"simulcast_targets,omitempty"`
	LatencyMode LiveStreamLatencyMode `json:"latency_mode"`
	Test *bool `json:"test,omitempty"`
	MaxContinuousDuration MaxContinuousDuration `json:"max_continuous_duration"`
	SrtPassphrase *string `json:"srt_passphrase,omitempty"`
	ActiveIngestProtocol *LiveStreamActiveIngestProtocol `json:"active_ingest_protocol,omitempty"`
	Meta *LiveStreamMetadata `json:"meta,omitempty"`
}

type SigningKey struct {
	Id string `json:"id"`
	CreatedAt string `json:"created_at"`
	PrivateKey []byte `json:"private_key,omitempty"`
}

type TrackType string

const (
	TrackTypeVideo TrackType = "video"
	TrackTypeAudio TrackType = "audio"
	TrackTypeText TrackType = "text"
)

type TrackTextType string

const (
	TrackTextTypeSubtitles TrackTextType = "subtitles"
)

type TrackTextSource string

const (
	TrackTextSourceUploaded TrackTextSource = "uploaded"
	TrackTextSourceEmbedded TrackTextSource = "embedded"
	TrackTextSourceGeneratedLive TrackTextSource = "generated_live"
	TrackTextSourceGeneratedLiveFinal TrackTextSource = "generated_live_final"
	TrackTextSourceGeneratedVod TrackTextSource = "generated_vod"
)

type TrackStatus string

const (
	TrackStatusPreparing TrackStatus = "preparing"
	TrackStatusReady TrackStatus = "ready"
	TrackStatusErrored TrackStatus = "errored"
	TrackStatusDeleted TrackStatus = "deleted"
)

type Track struct {
	Id *string `json:"id,omitempty"`
	Type *TrackType `json:"type,omitempty"`
	Duration *float64 `json:"duration,omitempty"`
	MaxWidth *int64 `json:"max_width,omitempty"`
	MaxHeight *int64 `json:"max_height,omitempty"`
	MaxFrameRate *float64 `json:"max_frame_rate,omitempty"`
	MaxChannels *int64 `json:"max_channels,omitempty"`
	TextType *TrackTextType `json:"text_type,omitempty"`
	TextSource *TrackTextSource `json:"text_source,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	Name *string `json:"name,omitempty"`
	ClosedCaptions *bool `json:"closed_captions,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Status *TrackStatus `json:"status,omitempty"`
	Primary *bool `json:"primary,omitempty"`
	AutoLanguageConfidence *float64 `json:"auto_language_confidence,omitempty"`
}

type PlaybackID struct {
	Id string `json:"id"`
	Policy PlaybackPolicy `json:"policy"`
	DrmConfigurationId *string `json:"drm_configuration_id,omitempty"`
}

type PlaybackPolicy string

const (
	PlaybackPolicyPublic PlaybackPolicy = "public"
	PlaybackPolicySigned PlaybackPolicy = "signed"
	PlaybackPolicyDrm PlaybackPolicy = "drm"
)

type UploadStatus string

const (
	UploadStatusWaiting UploadStatus = "waiting"
	UploadStatusAssetCreated UploadStatus = "asset_created"
	UploadStatusErrored UploadStatus = "errored"
	UploadStatusCancelled UploadStatus = "cancelled"
	UploadStatusTimedOut UploadStatus = "timed_out"
)

type UploadError struct {
	Type *string `json:"type,omitempty"`
	Message *string `json:"message,omitempty"`
}

type Upload struct {
	Id string `json:"id"`
	Timeout int32 `json:"timeout"`
	Status UploadStatus `json:"status"`
	NewAssetSettings *AssetOptions `json:"new_asset_settings,omitempty"`
	AssetId *string `json:"asset_id,omitempty"`
	Error *UploadError `json:"error,omitempty"`
	CorsOrigin string `json:"cors_origin"`
	Url *string `json:"url,omitempty"`
	Test *bool `json:"test,omitempty"`
}

type SimulcastTargetStatus string

const (
	SimulcastTargetStatusIdle SimulcastTargetStatus = "idle"
	SimulcastTargetStatusStarting SimulcastTargetStatus = "starting"
	SimulcastTargetStatusBroadcasting SimulcastTargetStatus = "broadcasting"
	SimulcastTargetStatusErrored SimulcastTargetStatus = "errored"
)

type SimulcastTargetErrorSeverity string

const (
	SimulcastTargetErrorSeverityNormal SimulcastTargetErrorSeverity = "normal"
	SimulcastTargetErrorSeverityFatal SimulcastTargetErrorSeverity = "fatal"
)

type SimulcastTarget struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	Status SimulcastTargetStatus `json:"status"`
	StreamKey *string `json:"stream_key,omitempty"`
	Url string `json:"url"`
	ErrorSeverity *SimulcastTargetErrorSeverity `json:"error_severity,omitempty"`
}

type PlaybackRestriction struct {
	Id string `json:"id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Referrer ReferrerDomainRestrictionSettings `json:"referrer"`
	UserAgent UserAgentRestrictionSettings `json:"user_agent"`
}

type ReferrerDomainRestrictionSettings struct {
	AllowedDomains []string `json:"allowed_domains,omitempty"`
	AllowNoReferrer *bool `json:"allow_no_referrer,omitempty"`
}

type UserAgentRestrictionSettings struct {
	AllowNoUserAgent *bool `json:"allow_no_user_agent,omitempty"`
	AllowHighRiskUserAgent *bool `json:"allow_high_risk_user_agent,omitempty"`
}

type ReferrerDomainRestrictionRequest struct {
	AllowedDomains []string `json:"allowed_domains"`
	AllowNoReferrer *bool `json:"allow_no_referrer,omitempty"`
}

type UserAgentRestrictionRequest struct {
	AllowNoUserAgent *bool `json:"allow_no_user_agent,omitempty"`
	AllowHighRiskUserAgent *bool `json:"allow_high_risk_user_agent,omitempty"`
}

type ListDeliveryUsageResponse struct {
	Data []DeliveryReport `json:"data"`
	Timeframe []int64 `json:"timeframe"`
	Limit int64 `json:"limit"`
	Page int32 `json:"page"`
}

type DeliveryReportAssetState string

const (
	DeliveryReportAssetStateReady DeliveryReportAssetState = "ready"
	DeliveryReportAssetStateErrored DeliveryReportAssetState = "errored"
	DeliveryReportAssetStateDeleted DeliveryReportAssetState = "deleted"
)

type DeliveryReportAssetResolutionTier string

const (
	DeliveryReportAssetResolutionTierAudioOnly DeliveryReportAssetResolutionTier = "audio-only"
	DeliveryReportAssetResolutionTier_720p DeliveryReportAssetResolutionTier = "720p"
	DeliveryReportAssetResolutionTier_1080p DeliveryReportAssetResolutionTier = "1080p"
	DeliveryReportAssetResolutionTier_1440p DeliveryReportAssetResolutionTier = "1440p"
	DeliveryReportAssetResolutionTier_2160p DeliveryReportAssetResolutionTier = "2160p"
)

type DeliveryReportAssetEncodingTier string

const (
	DeliveryReportAssetEncodingTierSmart DeliveryReportAssetEncodingTier = "smart"
	DeliveryReportAssetEncodingTierBaseline DeliveryReportAssetEncodingTier = "baseline"
	DeliveryReportAssetEncodingTierPremium DeliveryReportAssetEncodingTier = "premium"
)

type DeliveryReportAssetVideoQuality string

const (
	DeliveryReportAssetVideoQualityBasic DeliveryReportAssetVideoQuality = "basic"
	DeliveryReportAssetVideoQualityPlus DeliveryReportAssetVideoQuality = "plus"
	DeliveryReportAssetVideoQualityPremium DeliveryReportAssetVideoQuality = "premium"
)

type DeliveryReportDeliveredSecondsByResolution struct {
	Tier2160p *float64 `json:"tier_2160p,omitempty"`
	Tier1440p *float64 `json:"tier_1440p,omitempty"`
	Tier1080p *float64 `json:"tier_1080p,omitempty"`
	Tier720p *float64 `json:"tier_720p,omitempty"`
	TierAudioOnly *float64 `json:"tier_audio_only,omitempty"`
}

type DeliveryReport struct {
	LiveStreamId *string `json:"live_stream_id,omitempty"`
	AssetId string `json:"asset_id"`
	Passthrough *string `json:"passthrough,omitempty"`
	CreatedAt string `json:"created_at"`
	DeletedAt *string `json:"deleted_at,omitempty"`
	AssetState DeliveryReportAssetState `json:"asset_state"`
	AssetDuration float64 `json:"asset_duration"`
	AssetResolutionTier DeliveryReportAssetResolutionTier `json:"asset_resolution_tier"`
	AssetEncodingTier DeliveryReportAssetEncodingTier `json:"asset_encoding_tier"`
	AssetVideoQuality *DeliveryReportAssetVideoQuality `json:"asset_video_quality,omitempty"`
	DeliveredSeconds float64 `json:"delivered_seconds"`
	DeliveredSecondsByResolution DeliveryReportDeliveredSecondsByResolution `json:"delivered_seconds_by_resolution"`
}

type ListDRMConfigurationsResponse struct {
	Data []DRMConfiguration `json:"data"`
}

type DRMConfigurationResponse struct {
	Data DRMConfiguration `json:"data"`
}

type DRMConfiguration struct {
	Id string `json:"id"`
}

type MaxContinuousDuration int32

type LiveStreamMetadata struct {
	Title *string `json:"title,omitempty"`
}

type AssetDirective struct {
	Id string `json:"id"`
}

type ListVideoViewsResponse struct {
	Data []AbridgedVideoView `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type VideoViewResponse struct {
	Data VideoView `json:"data"`
	Timeframe []int64 `json:"timeframe"`
	TotalRowCount int64 `json:"total_row_count"`
}

type ListErrorsResponse struct {
	Data []Error `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type Error struct {
	Id int64 `json:"id"`
	Percentage float64 `json:"percentage"`
	Notes string `json:"notes"`
	Message string `json:"message"`
	LastSeen string `json:"last_seen"`
	Description string `json:"description"`
	Count int64 `json:"count"`
	Code int64 `json:"code"`
	PlayerErrorCode string `json:"player_error_code"`
}

type ListFiltersResponseData struct {
	Basic []string `json:"basic"`
	Advanced []string `json:"advanced"`
}

type ListFiltersResponse struct {
	Data ListFiltersResponseData `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type ListFilterValuesResponse struct {
	Data []FilterValue `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type FilterValue struct {
	Value string `json:"value"`
	TotalCount int64 `json:"total_count"`
}

type ListDimensionsResponseData struct {
	Basic []string `json:"basic"`
	Advanced []string `json:"advanced"`
}

type ListDimensionsResponse struct {
	Data ListDimensionsResponseData `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type ListDimensionValuesResponse struct {
	Data []DimensionValue `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type DimensionValue struct {
	Value string `json:"value"`
	TotalCount int64 `json:"total_count"`
}

type ListExportsResponse struct {
	Data []string `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type ListVideoViewExportsResponse struct {
	Data []ExportDate `json:"data"`
	TotalRowCount int32 `json:"total_row_count"`
	Timeframe []int32 `json:"timeframe"`
}

type ExportDate struct {
	ExportDate string `json:"export_date"`
	Files []ExportFile `json:"files"`
}

type ExportFile struct {
	Version int32 `json:"version"`
	Type string `json:"type"`
	Path string `json:"path"`
}

type ListBreakdownValuesResponseMeta struct {
	Granularity *string `json:"granularity,omitempty"`
	Aggregation *string `json:"aggregation,omitempty"`
}

type ListBreakdownValuesResponse struct {
	Data []BreakdownValue `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
	Meta ListBreakdownValuesResponseMeta `json:"meta"`
}

type BreakdownValue struct {
	Views int64 `json:"views"`
	Value float64 `json:"value"`
	TotalWatchTime int64 `json:"total_watch_time"`
	TotalPlayingTime int64 `json:"total_playing_time"`
	NegativeImpact int32 `json:"negative_impact"`
	Field string `json:"field"`
}

type GetOverallValuesResponseMeta struct {
	Granularity *string `json:"granularity,omitempty"`
	Aggregation *string `json:"aggregation,omitempty"`
}

type GetOverallValuesResponse struct {
	Data OverallValues `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
	Meta GetOverallValuesResponseMeta `json:"meta"`
}

type OverallValues struct {
	Value float64 `json:"value"`
	TotalWatchTime int64 `json:"total_watch_time"`
	TotalViews int64 `json:"total_views"`
	TotalPlayingTime int64 `json:"total_playing_time"`
	GlobalValue *float64 `json:"global_value,omitempty"`
}

type ListInsightsResponseMeta struct {
	Granularity *string `json:"granularity,omitempty"`
	Aggregation *string `json:"aggregation,omitempty"`
}

type ListInsightsResponse struct {
	Data []Insight `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
	Meta ListInsightsResponseMeta `json:"meta"`
}

type Insight struct {
	TotalWatchTime int64 `json:"total_watch_time"`
	TotalPlayingTime int64 `json:"total_playing_time"`
	TotalViews int64 `json:"total_views"`
	NegativeImpactScore float32 `json:"negative_impact_score"`
	Metric float64 `json:"metric"`
	FilterValue string `json:"filter_value"`
	FilterColumn string `json:"filter_column"`
}

type GetMetricTimeseriesDataResponseMeta struct {
	Granularity *string `json:"granularity,omitempty"`
	Aggregation *string `json:"aggregation,omitempty"`
}

type GetMetricTimeseriesDataResponse struct {
	Data [][]string `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
	Meta GetMetricTimeseriesDataResponseMeta `json:"meta"`
}

type ListAllMetricValuesResponse struct {
	Data []Score `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type Score struct {
	WatchTime *int64 `json:"watch_time,omitempty"`
	ViewCount *int64 `json:"view_count,omitempty"`
	UniqueViewers *int64 `json:"unique_viewers,omitempty"`
	StartedViews *int64 `json:"started_views,omitempty"`
	TotalPlayingTime *int64 `json:"total_playing_time,omitempty"`
	Name string `json:"name"`
	EndedViews *int64 `json:"ended_views,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Type *string `json:"type,omitempty"`
	Metric *string `json:"metric,omitempty"`
	Items []Metric `json:"items,omitempty"`
}

type Metric struct {
	Value float64 `json:"value"`
	Type string `json:"type"`
	Name string `json:"name"`
	Metric string `json:"metric"`
	Measurement *string `json:"measurement,omitempty"`
}

type ListMonitoringDimensionsResponseData struct {
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
}

type ListMonitoringDimensionsResponse struct {
	Data []ListMonitoringDimensionsResponseData `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type ListMonitoringMetricsResponseData struct {
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
}

type ListMonitoringMetricsResponse struct {
	Data []ListMonitoringMetricsResponseData `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type GetMonitoringBreakdownResponse struct {
	Data []MonitoringBreakdownValue `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type MonitoringBreakdownValue struct {
	Value string `json:"value"`
	NegativeImpact int64 `json:"negative_impact"`
	MetricValue float64 `json:"metric_value"`
	DisplayValue *string `json:"display_value,omitempty"`
	ConcurrentViewers int64 `json:"concurrent_viewers"`
	StartingUpViewers int64 `json:"starting_up_viewers"`
}

type GetMonitoringBreakdownTimeseriesResponse struct {
	Data []MonitoringBreakdownTimeseriesValues `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type MonitoringBreakdownTimeseriesValues struct {
	Values []MonitoringBreakdownTimeseriesDatapoint `json:"values"`
	Date string `json:"date"`
}

type MonitoringBreakdownTimeseriesDatapoint struct {
	Value string `json:"value"`
	MetricValue float64 `json:"metric_value"`
	ConcurrentViewers int64 `json:"concurrent_viewers"`
	StartingUpViewers int64 `json:"starting_up_viewers"`
}

type GetMonitoringHistogramTimeseriesResponseMeta struct {
	BucketUnit string `json:"bucket_unit"`
	Buckets []MonitoringHistogramTimeseriesBucket `json:"buckets"`
}

type GetMonitoringHistogramTimeseriesResponse struct {
	Meta GetMonitoringHistogramTimeseriesResponseMeta `json:"meta"`
	Data []MonitoringHistogramTimeseriesDatapoint `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type MonitoringHistogramTimeseriesDatapoint struct {
	Timestamp string `json:"timestamp"`
	Sum int64 `json:"sum"`
	P95 float64 `json:"p95"`
	Median float64 `json:"median"`
	MaxPercentage float64 `json:"max_percentage"`
	BucketValues []MonitoringHistogramTimeseriesBucketValues `json:"bucket_values"`
	Average float64 `json:"average"`
}

type MonitoringHistogramTimeseriesBucket struct {
	Start int64 `json:"start"`
	End int64 `json:"end"`
}

type MonitoringHistogramTimeseriesBucketValues struct {
	Percentage float64 `json:"percentage"`
	Count int64 `json:"count"`
}

type GetMonitoringTimeseriesResponse struct {
	Data []MonitoringTimeseriesDatapoint `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type MonitoringTimeseriesDatapoint struct {
	Value float64 `json:"value"`
	Date string `json:"date"`
	ConcurrentViewers int64 `json:"concurrent_viewers"`
}

type ListRealTimeDimensionsResponseData struct {
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
}

type ListRealTimeDimensionsResponse struct {
	Data []ListRealTimeDimensionsResponseData `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type ListRealTimeMetricsResponseData struct {
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
}

type ListRealTimeMetricsResponse struct {
	Data []ListRealTimeMetricsResponseData `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type GetRealTimeBreakdownResponse struct {
	Data []RealTimeBreakdownValue `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type RealTimeBreakdownValue struct {
	Value string `json:"value"`
	NegativeImpact int64 `json:"negative_impact"`
	MetricValue float64 `json:"metric_value"`
	DisplayValue *string `json:"display_value,omitempty"`
	ConcurrentViewers int64 `json:"concurrent_viewers"`
	StartingUpViewers int64 `json:"starting_up_viewers"`
}

type GetRealTimeHistogramTimeseriesResponseMeta struct {
	BucketUnit string `json:"bucket_unit"`
	Buckets []RealTimeHistogramTimeseriesBucket `json:"buckets"`
}

type GetRealTimeHistogramTimeseriesResponse struct {
	Meta GetRealTimeHistogramTimeseriesResponseMeta `json:"meta"`
	Data []RealTimeHistogramTimeseriesDatapoint `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type RealTimeHistogramTimeseriesDatapoint struct {
	Timestamp string `json:"timestamp"`
	Sum int64 `json:"sum"`
	P95 float64 `json:"p95"`
	Median float64 `json:"median"`
	MaxPercentage float64 `json:"max_percentage"`
	BucketValues []RealTimeHistogramTimeseriesBucketValues `json:"bucket_values"`
	Average float64 `json:"average"`
}

type RealTimeHistogramTimeseriesBucket struct {
	Start int64 `json:"start"`
	End int64 `json:"end"`
}

type RealTimeHistogramTimeseriesBucketValues struct {
	Percentage float64 `json:"percentage"`
	Count int64 `json:"count"`
}

type GetRealTimeTimeseriesResponse struct {
	Data []RealTimeTimeseriesDatapoint `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type RealTimeTimeseriesDatapoint struct {
	Value float64 `json:"value"`
	Date string `json:"date"`
	ConcurrentViewers int64 `json:"concurrent_viewers"`
}

type ListIncidentsResponse struct {
	Data []Incident `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type ListRelatedIncidentsResponse struct {
	Data []Incident `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type IncidentResponse struct {
	Data Incident `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type Incident struct {
	Threshold float64 `json:"threshold"`
	Status string `json:"status"`
	StartedAt string `json:"started_at"`
	Severity string `json:"severity"`
	SampleSizeUnit string `json:"sample_size_unit"`
	SampleSize int64 `json:"sample_size"`
	ResolvedAt string `json:"resolved_at"`
	Notifications []IncidentNotification `json:"notifications"`
	NotificationRules []IncidentNotificationRule `json:"notification_rules"`
	Measurement string `json:"measurement"`
	MeasuredValueOnClose float64 `json:"measured_value_on_close"`
	MeasuredValue float64 `json:"measured_value"`
	IncidentKey string `json:"incident_key"`
	Impact string `json:"impact"`
	Id string `json:"id"`
	ErrorDescription string `json:"error_description"`
	Description string `json:"description"`
	Breakdowns []IncidentBreakdown `json:"breakdowns"`
	AffectedViewsPerHourOnOpen int64 `json:"affected_views_per_hour_on_open"`
	AffectedViewsPerHour int64 `json:"affected_views_per_hour"`
	AffectedViews int64 `json:"affected_views"`
}

type IncidentBreakdown struct {
	Value string `json:"value"`
	Name string `json:"name"`
	Id string `json:"id"`
}

type IncidentNotification struct {
	QueuedAt string `json:"queued_at"`
	Id int64 `json:"id"`
	AttemptedAt string `json:"attempted_at"`
}

type IncidentNotificationRule struct {
	Status string `json:"status"`
	Rules []NotificationRule `json:"rules"`
	PropertyId string `json:"property_id"`
	Id string `json:"id"`
	Action string `json:"action"`
}

type NotificationRule struct {
	Value string `json:"value"`
	Name string `json:"name"`
	Id string `json:"id"`
}

type VideoView struct {
	ViewTotalUpscaling string `json:"view_total_upscaling"`
	PrerollAdAssetHostname string `json:"preroll_ad_asset_hostname"`
	PlayerSourceDomain string `json:"player_source_domain"`
	Region string `json:"region"`
	ViewerUserAgent string `json:"viewer_user_agent"`
	PrerollRequested bool `json:"preroll_requested"`
	PageType string `json:"page_type"`
	StartupScore string `json:"startup_score"`
	ViewSeekDuration int64 `json:"view_seek_duration"`
	CountryName string `json:"country_name"`
	PlayerSourceHeight int32 `json:"player_source_height"`
	Longitude string `json:"longitude"`
	BufferingCount int64 `json:"buffering_count"`
	VideoDuration int64 `json:"video_duration"`
	PlayerSourceType string `json:"player_source_type"`
	City string `json:"city"`
	ViewId string `json:"view_id"`
	PlatformDescription string `json:"platform_description"`
	VideoStartupPrerollRequestTime int64 `json:"video_startup_preroll_request_time"`
	ViewerDeviceName string `json:"viewer_device_name"`
	VideoSeries string `json:"video_series"`
	ViewerApplicationName string `json:"viewer_application_name"`
	UpdatedAt string `json:"updated_at"`
	ViewTotalContentPlaybackTime int64 `json:"view_total_content_playback_time"`
	Cdn string `json:"cdn"`
	PlayerInstanceId string `json:"player_instance_id"`
	VideoLanguage string `json:"video_language"`
	PlayerSourceWidth int32 `json:"player_source_width"`
	PlayerErrorMessage string `json:"player_error_message"`
	PlayerMuxPluginVersion string `json:"player_mux_plugin_version"`
	Watched bool `json:"watched"`
	PlaybackScore string `json:"playback_score"`
	PageUrl string `json:"page_url"`
	Metro string `json:"metro"`
	ViewMaxRequestLatency int64 `json:"view_max_request_latency"`
	RequestsForFirstPreroll int64 `json:"requests_for_first_preroll"`
	ViewTotalDownscaling string `json:"view_total_downscaling"`
	Latitude string `json:"latitude"`
	PlayerSourceHostName string `json:"player_source_host_name"`
	InsertedAt string `json:"inserted_at"`
	ViewEnd string `json:"view_end"`
	MuxEmbedVersion string `json:"mux_embed_version"`
	PlayerLanguage string `json:"player_language"`
	PageLoadTime int64 `json:"page_load_time"`
	ViewerDeviceCategory string `json:"viewer_device_category"`
	VideoStartupPrerollLoadTime int64 `json:"video_startup_preroll_load_time"`
	PlayerVersion string `json:"player_version"`
	WatchTime int64 `json:"watch_time"`
	PlayerSourceStreamType string `json:"player_source_stream_type"`
	PrerollAdTagHostname string `json:"preroll_ad_tag_hostname"`
	ViewerDeviceManufacturer string `json:"viewer_device_manufacturer"`
	RebufferingScore string `json:"rebuffering_score"`
	ExperimentName string `json:"experiment_name"`
	ViewerOsVersion string `json:"viewer_os_version"`
	PlayerPreload bool `json:"player_preload"`
	BufferingDuration int64 `json:"buffering_duration"`
	PlayerViewCount int64 `json:"player_view_count"`
	PlayerSoftware string `json:"player_software"`
	PlayerLoadTime int64 `json:"player_load_time"`
	PlatformSummary string `json:"platform_summary"`
	VideoEncodingVariant string `json:"video_encoding_variant"`
	PlayerWidth int32 `json:"player_width"`
	ViewSeekCount int64 `json:"view_seek_count"`
	ViewerExperienceScore string `json:"viewer_experience_score"`
	ViewErrorId int32 `json:"view_error_id"`
	VideoVariantName string `json:"video_variant_name"`
	PrerollPlayed bool `json:"preroll_played"`
	ViewerApplicationEngine string `json:"viewer_application_engine"`
	ViewerOsArchitecture string `json:"viewer_os_architecture"`
	PlayerErrorCode string `json:"player_error_code"`
	BufferingRate string `json:"buffering_rate"`
	Events []VideoViewEvent `json:"events"`
	PlayerName string `json:"player_name"`
	ViewStart string `json:"view_start"`
	ViewAverageRequestThroughput int64 `json:"view_average_request_throughput"`
	VideoProducer string `json:"video_producer"`
	ErrorTypeId int32 `json:"error_type_id"`
	MuxViewerId string `json:"mux_viewer_id"`
	VideoId string `json:"video_id"`
	ContinentCode string `json:"continent_code"`
	SessionId string `json:"session_id"`
	ExitBeforeVideoStart bool `json:"exit_before_video_start"`
	VideoContentType string `json:"video_content_type"`
	ViewerOsFamily string `json:"viewer_os_family"`
	PlayerPoster string `json:"player_poster"`
	ViewAverageRequestLatency int64 `json:"view_average_request_latency"`
	VideoVariantId string `json:"video_variant_id"`
	PlayerSourceDuration int64 `json:"player_source_duration"`
	PlayerSourceUrl string `json:"player_source_url"`
	MuxApiVersion string `json:"mux_api_version"`
	VideoTitle string `json:"video_title"`
	Id string `json:"id"`
	ShortTime string `json:"short_time"`
	RebufferPercentage string `json:"rebuffer_percentage"`
	TimeToFirstFrame int64 `json:"time_to_first_frame"`
	ViewerUserId string `json:"viewer_user_id"`
	VideoStreamType string `json:"video_stream_type"`
	PlayerStartupTime int64 `json:"player_startup_time"`
	ViewerApplicationVersion string `json:"viewer_application_version"`
	ViewMaxDownscalePercentage string `json:"view_max_downscale_percentage"`
	ViewMaxUpscalePercentage string `json:"view_max_upscale_percentage"`
	CountryCode string `json:"country_code"`
	UsedFullscreen bool `json:"used_fullscreen"`
	Isp string `json:"isp"`
	PropertyId int64 `json:"property_id"`
	PlayerAutoplay bool `json:"player_autoplay"`
	PlayerHeight int32 `json:"player_height"`
	Asn int64 `json:"asn"`
	AsnName string `json:"asn_name"`
	QualityScore string `json:"quality_score"`
	PlayerSoftwareVersion string `json:"player_software_version"`
	PlayerMuxPluginName string `json:"player_mux_plugin_name"`
	SubPropertyId string `json:"sub_property_id"`
	PlayerRemotePlayed bool `json:"player_remote_played"`
	ViewMaxPlayheadPosition string `json:"view_max_playhead_position"`
	ViewPlayingTime string `json:"view_playing_time"`
	ViewSessionId string `json:"view_session_id"`
	ViewerConnectionType string `json:"viewer_connection_type"`
	ViewerDeviceModel string `json:"viewer_device_model"`
	WeightedAverageBitrate float64 `json:"weighted_average_bitrate"`
	Custom1 string `json:"custom_1"`
	Custom2 string `json:"custom_2"`
	Custom3 string `json:"custom_3"`
	Custom4 string `json:"custom_4"`
	Custom5 string `json:"custom_5"`
	Custom6 string `json:"custom_6"`
	Custom7 string `json:"custom_7"`
	Custom8 string `json:"custom_8"`
	Custom9 string `json:"custom_9"`
	Custom10 string `json:"custom_10"`
	LiveStreamLatency int64 `json:"live_stream_latency"`
	AssetId string `json:"asset_id"`
	EnvironmentId string `json:"environment_id"`
	LiveStreamId string `json:"live_stream_id"`
	MuxEmbed string `json:"mux_embed"`
	PlaybackId string `json:"playback_id"`
	PlayerErrorContext *string `json:"player_error_context,omitempty"`
	ViewDrmType string `json:"view_drm_type"`
	ViewDroppedFrameCount int64 `json:"view_dropped_frame_count"`
	ViewHasAd bool `json:"view_has_ad"`
	VideoStartupFailure bool `json:"video_startup_failure"`
	AdAttemptCount int32 `json:"ad_attempt_count"`
	AdBreakCount int32 `json:"ad_break_count"`
	AdBreakErrorCount int32 `json:"ad_break_error_count"`
	AdBreakErrorPercentage string `json:"ad_break_error_percentage"`
	AdErrorCount int32 `json:"ad_error_count"`
	AdErrorPercentage string `json:"ad_error_percentage"`
	AdImpressionCount int32 `json:"ad_impression_count"`
	AdStartupErrorCount int32 `json:"ad_startup_error_count"`
	AdStartupErrorPercentage string `json:"ad_startup_error_percentage"`
	AdExitBeforeStartCount int32 `json:"ad_exit_before_start_count"`
	AdExitBeforeStartPercentage string `json:"ad_exit_before_start_percentage"`
	RenditionChangeCount int32 `json:"rendition_change_count"`
	RenditionUpshiftCount int32 `json:"rendition_upshift_count"`
	RenditionDownshiftCount int32 `json:"rendition_downshift_count"`
	LongResume bool `json:"long_resume"`
	LongRebuffering bool `json:"long_rebuffering"`
	PlaybackFailureErrorTypeId int32 `json:"playback_failure_error_type_id"`
	PlaybackBusinessExceptionErrorTypeId int32 `json:"playback_business_exception_error_type_id"`
	VideoStartupBusinessExceptionErrorTypeId int32 `json:"video_startup_business_exception_error_type_id"`
	PlaybackFailure bool `json:"playback_failure"`
	AdPlaybackFailureErrorTypeId int32 `json:"ad_playback_failure_error_type_id"`
	ViewContentStartupTime int32 `json:"view_content_startup_time"`
	AdPrerollStartupTime int32 `json:"ad_preroll_startup_time"`
	ViewDropped bool `json:"view_dropped"`
	ClientApplicationName string `json:"client_application_name"`
	ClientApplicationVersion string `json:"client_application_version"`
	VideoAffiliate string `json:"video_affiliate"`
	ViewerPlan string `json:"viewer_plan"`
	ViewerPlanStatus string `json:"viewer_plan_status"`
	ViewerPlanCategory string `json:"viewer_plan_category"`
	ViewDrmLevel string `json:"view_drm_level"`
	VideoBrand string `json:"video_brand"`
	UsedPip bool `json:"used_pip"`
	TimeShiftEnabled bool `json:"time_shift_enabled"`
	UsedCaptions bool `json:"used_captions"`
	VideoCodec string `json:"video_codec"`
	AudioCodec string `json:"audio_codec"`
	VideoDynamicRangeType string `json:"video_dynamic_range_type"`
	VideoSourceHeightInitial int32 `json:"video_source_height_initial"`
	VideoSourceWidthInitial int32 `json:"video_source_width_initial"`
	VideoSourceBitrateInitial int64 `json:"video_source_bitrate_initial"`
	VideoCodecInitial string `json:"video_codec_initial"`
	AudioCodecInitial string `json:"audio_codec_initial"`
	VideoSourceFpsInitial float64 `json:"video_source_fps_initial"`
	VideoDynamicRangeTypeInitial string `json:"video_dynamic_range_type_initial"`
	VideoSourceFps float64 `json:"video_source_fps"`
	VideoSourceBitrate int64 `json:"video_source_bitrate"`
	VideoSourceHeight int32 `json:"video_source_height"`
	VideoSourceWidth int32 `json:"video_source_width"`
	ViewCdnEdgePop string `json:"view_cdn_edge_pop"`
	ViewCdnOrigin string `json:"view_cdn_origin"`
	VideoCreatorId string `json:"video_creator_id"`
	VideoCdnTrace []string `json:"video_cdn_trace"`
}

type AbridgedVideoView struct {
	Id string `json:"id"`
	ViewerOsFamily string `json:"viewer_os_family"`
	ViewerApplicationName string `json:"viewer_application_name"`
	VideoTitle string `json:"video_title"`
	TotalRowCount int64 `json:"total_row_count"`
	PlayerErrorMessage string `json:"player_error_message"`
	PlayerErrorCode string `json:"player_error_code"`
	ErrorTypeId int32 `json:"error_type_id"`
	CountryCode string `json:"country_code"`
	ViewStart string `json:"view_start"`
	ViewEnd string `json:"view_end"`
	ViewerExperienceScore float32 `json:"viewer_experience_score"`
	WatchTime int32 `json:"watch_time"`
	PlaybackFailure bool `json:"playback_failure"`
}

type VideoViewEvent struct {
	ViewerTime int64 `json:"viewer_time"`
	PlaybackTime int64 `json:"playback_time"`
	Name string `json:"name"`
	EventTime int64 `json:"event_time"`
	Details map[string]any `json:"details"`
}

type Annotation struct {
	Id string `json:"id"`
	Note string `json:"note"`
	Date time.Time `json:"date"`
	SubPropertyId *string `json:"sub_property_id,omitempty"`
}

type AnnotationResponse struct {
	Data Annotation `json:"data"`
}

type AnnotationInput struct {
	Note string `json:"note"`
	Date int64 `json:"date"`
	SubPropertyId *string `json:"sub_property_id,omitempty"`
}

type ListAnnotationsResponse struct {
	Data []Annotation `json:"data"`
	TotalRowCount int `json:"total_row_count"`
	Timeframe []any `json:"timeframe,omitempty"`
}

type GetEngagementHeatmapResponse struct {
	Data EngagementHeatmap `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type EngagementHeatmap struct {
	Value []float64 `json:"value"`
	TotalViews int64 `json:"total_views"`
}

type GetEngagementHotspotsResponse struct {
	Data EngagementHotspots `json:"data"`
	TotalRowCount int64 `json:"total_row_count"`
	Timeframe []int64 `json:"timeframe"`
}

type EngagementHotspots struct {
	Hotspots []Hotspot `json:"hotspots"`
	TotalViews int64 `json:"total_views"`
}

type Hotspot struct {
	StartMs int64 `json:"start_ms"`
	EndMs int64 `json:"end_ms"`
	Score float64 `json:"score"`
}

type UsageExport struct {
	Date string `json:"date"`
	FileSize int `json:"file_size"`
	DownloadUrl string `json:"download_url"`
	DownloadUrlExpiresAt int `json:"download_url_expires_at"`
}

type UsageExportsMeta struct {
	Page int `json:"page"`
	Pages int `json:"pages"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type ListUsageExportsResponse struct {
	Data []UsageExport `json:"data"`
	Meta UsageExportsMeta `json:"meta"`
}

type WhoAmIResponseData struct {
	Permissions []string `json:"permissions"`
	OrganizationName string `json:"organization_name"`
	OrganizationId string `json:"organization_id"`
	EnvironmentType string `json:"environment_type"`
	EnvironmentName string `json:"environment_name"`
	EnvironmentId string `json:"environment_id"`
	AccessTokenName string `json:"access_token_name"`
}

type WhoAmIResponse struct {
	Data WhoAmIResponseData `json:"data"`
}

type ActionOnFlaggedAction string

const (
	ActionOnFlaggedActionDeletePlaybackIds ActionOnFlaggedAction = "delete_playback_ids"
)

type ActionOnFlagged struct {
	Action ActionOnFlaggedAction `json:"action"`
}

type AskQuestionsBindingWorkflow string

const (
	AskQuestionsBindingWorkflowAskQuestions AskQuestionsBindingWorkflow = "ask-questions"
)

type AskQuestionsBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow AskQuestionsBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params AskQuestionsBindingParameters `json:"params"`
}

type AskQuestionsBindingParametersQuestions struct {
	Question string `json:"question"`
	AnswerOptions []string `json:"answer_options,omitempty"`
	FreeFormReply *bool `json:"free_form_reply,omitempty"`
}

type AskQuestionsBindingParameters struct {
	Questions []AskQuestionsBindingParametersQuestions `json:"questions"`
	LanguageCode *string `json:"language_code,omitempty"`
	MaxFreeFormAnswerLength *int `json:"max_free_form_answer_length,omitempty"`
}

type AskQuestionsJobWorkflow string

const (
	AskQuestionsJobWorkflowAskQuestions AskQuestionsJobWorkflow = "ask-questions"
)

type AskQuestionsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow AskQuestionsJobWorkflow `json:"workflow"`
	Parameters AskQuestionsJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *AskQuestionsJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type AskQuestionsJobOutputsAnswers struct {
	Question string `json:"question"`
	Answer *string `json:"answer"`
	Confidence float64 `json:"confidence"`
	Reasoning string `json:"reasoning"`
	Skipped bool `json:"skipped"`
}

type AskQuestionsJobOutputs struct {
	Answers []AskQuestionsJobOutputsAnswers `json:"answers"`
}

type AskQuestionsJobParametersQuestions struct {
	Question string `json:"question"`
	AnswerOptions []string `json:"answer_options,omitempty"`
	FreeFormReply *bool `json:"free_form_reply,omitempty"`
}

type AskQuestionsJobParameters struct {
	AssetId string `json:"asset_id"`
	Questions []AskQuestionsJobParametersQuestions `json:"questions"`
	LanguageCode *string `json:"language_code,omitempty"`
	MaxFreeFormAnswerLength *int `json:"max_free_form_answer_length,omitempty"`
}

type AskQuestionsJobResponse struct {
	Data AskQuestionsJob `json:"data"`
}

type CancelJobResponse struct {
	Data JobSummary `json:"data"`
}

type ChapterGranularity string

const (
	ChapterGranularityCoarse ChapterGranularity = "coarse"
	ChapterGranularityBalanced ChapterGranularity = "balanced"
	ChapterGranularityFine ChapterGranularity = "fine"
)

type ChapterStyle string

const (
	ChapterStyleDescriptive ChapterStyle = "descriptive"
	ChapterStylePunchy ChapterStyle = "punchy"
	ChapterStyleEducational ChapterStyle = "educational"
	ChapterStyleSeo ChapterStyle = "seo"
	ChapterStylePlatformNeutral ChapterStyle = "platform_neutral"
)

type CreateAskQuestionsJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters AskQuestionsJobParameters `json:"parameters"`
}

type CreateDirectiveRequest struct {
	Name string `json:"name"`
	Subject DirectiveSubject `json:"subject"`
	Resources []any `json:"resources,omitempty"`
	Workflows []WorkflowBinding `json:"workflows"`
}

type CreateEditCaptionsJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters EditCaptionsJobParameters `json:"parameters"`
}

type CreateFindBestThumbnailsJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters FindBestThumbnailsJobParameters `json:"parameters"`
}

type CreateFindKeyMomentsJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters FindKeyMomentsJobParameters `json:"parameters"`
}

type CreateFindScenesJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters FindScenesJobParameters `json:"parameters"`
}

type CreateGenerateChaptersJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters GenerateChaptersJobParameters `json:"parameters"`
}

type CreateGenerateEngagementInsightsJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters GenerateEngagementInsightsJobParameters `json:"parameters"`
}

type CreateGeneratePremiumCaptionsJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters GeneratePremiumCaptionsJobParameters `json:"parameters"`
}

type CreateModerateJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters ModerateJobParameters `json:"parameters"`
}

type CreateSummarizeJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters SummarizeJobParameters `json:"parameters"`
}

type CreateTranslateAudioJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters TranslateAudioJobParameters `json:"parameters"`
}

type CreateTranslateCaptionsJobRequest struct {
	Passthrough *string `json:"passthrough,omitempty"`
	Parameters TranslateCaptionsJobParameters `json:"parameters"`
}

type Directive struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Subject DirectiveSubject `json:"subject"`
	Resources []any `json:"resources"`
	Workflows []WorkflowBinding `json:"workflows"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
}

type DirectiveListResponse struct {
	Data []Directive `json:"data"`
	TotalRowCount int `json:"total_row_count"`
}

type DirectiveResponse struct {
	Data Directive `json:"data"`
}

type DirectiveRunStatus string

const (
	DirectiveRunStatusPending DirectiveRunStatus = "pending"
)

type DirectiveRun struct {
	RunId string `json:"run_id"`
	SubjectId string `json:"subject_id"`
	Status DirectiveRunStatus `json:"status"`
}

type DirectiveRunDetailStatus string

const (
	DirectiveRunDetailStatusPending DirectiveRunDetailStatus = "pending"
	DirectiveRunDetailStatusDispatching DirectiveRunDetailStatus = "dispatching"
	DirectiveRunDetailStatusRunning DirectiveRunDetailStatus = "running"
	DirectiveRunDetailStatusWaiting DirectiveRunDetailStatus = "waiting"
	DirectiveRunDetailStatusCompleted DirectiveRunDetailStatus = "completed"
	DirectiveRunDetailStatusPartial DirectiveRunDetailStatus = "partial"
	DirectiveRunDetailStatusErrored DirectiveRunDetailStatus = "errored"
)

type DirectiveRunDetail struct {
	RunId string `json:"run_id"`
	SubjectId string `json:"subject_id"`
	Status DirectiveRunDetailStatus `json:"status"`
	NodeStates []NodeState `json:"node_states"`
	StartedAt int `json:"started_at"`
	CompletedAt *int `json:"completed_at"`
}

type DirectiveRunDetailResponse struct {
	Data DirectiveRunDetail `json:"data"`
}

type DirectiveRunListResponse struct {
	Data []DirectiveRunDetail `json:"data"`
	TotalRowCount int `json:"total_row_count"`
}

type DirectiveRunResponse struct {
	Data DirectiveRun `json:"data"`
}

type DirectiveSubjectType string

const (
	DirectiveSubjectTypeVideoAsset DirectiveSubjectType = "video.asset"
	DirectiveSubjectTypeVideoLiveStream DirectiveSubjectType = "video.live_stream"
)

type DirectiveSubject struct {
	Type DirectiveSubjectType `json:"type"`
}

type EditCaptionsBindingWorkflow string

const (
	EditCaptionsBindingWorkflowEditCaptions EditCaptionsBindingWorkflow = "edit-captions"
)

type EditCaptionsBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow EditCaptionsBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params *EditCaptionsBindingParameters `json:"params,omitempty"`
}

type EditCaptionsBindingParametersAutoCensorProfanityDetectionMethod string

const (
	EditCaptionsBindingParametersAutoCensorProfanityDetectionMethodLlm EditCaptionsBindingParametersAutoCensorProfanityDetectionMethod = "llm"
)

type EditCaptionsBindingParametersAutoCensorProfanityMode string

const (
	EditCaptionsBindingParametersAutoCensorProfanityModeBlank EditCaptionsBindingParametersAutoCensorProfanityMode = "blank"
	EditCaptionsBindingParametersAutoCensorProfanityModeRemove EditCaptionsBindingParametersAutoCensorProfanityMode = "remove"
	EditCaptionsBindingParametersAutoCensorProfanityModeMask EditCaptionsBindingParametersAutoCensorProfanityMode = "mask"
)

type EditCaptionsBindingParametersAutoCensorProfanity struct {
	DetectionMethod *EditCaptionsBindingParametersAutoCensorProfanityDetectionMethod `json:"detection_method,omitempty"`
	Mode *EditCaptionsBindingParametersAutoCensorProfanityMode `json:"mode,omitempty"`
	AlwaysCensor []string `json:"always_censor,omitempty"`
	NeverCensor []string `json:"never_censor,omitempty"`
}

type EditCaptionsBindingParametersReplacements struct {
	Find string `json:"find"`
	Replace string `json:"replace"`
	CaseSensitive *bool `json:"case_sensitive,omitempty"`
}

type EditCaptionsBindingParameters struct {
	AutoCensorProfanity *EditCaptionsBindingParametersAutoCensorProfanity `json:"auto_censor_profanity,omitempty"`
	Replacements []EditCaptionsBindingParametersReplacements `json:"replacements,omitempty"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
	DeleteOriginalTrack *bool `json:"delete_original_track,omitempty"`
	TrackNameSuffix *string `json:"track_name_suffix,omitempty"`
}

type EditCaptionsJobWorkflow string

const (
	EditCaptionsJobWorkflowEditCaptions EditCaptionsJobWorkflow = "edit-captions"
)

type EditCaptionsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow EditCaptionsJobWorkflow `json:"workflow"`
	Parameters EditCaptionsJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *EditCaptionsJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type EditCaptionsJobOutputs struct {
	TotalReplacementCount int `json:"total_replacement_count"`
	UploadedTrackId *string `json:"uploaded_track_id,omitempty"`
	TemporaryVttUrl *string `json:"temporary_vtt_url,omitempty"`
}

type EditCaptionsJobParametersAutoCensorProfanityDetectionMethod string

const (
	EditCaptionsJobParametersAutoCensorProfanityDetectionMethodLlm EditCaptionsJobParametersAutoCensorProfanityDetectionMethod = "llm"
)

type EditCaptionsJobParametersAutoCensorProfanityMode string

const (
	EditCaptionsJobParametersAutoCensorProfanityModeBlank EditCaptionsJobParametersAutoCensorProfanityMode = "blank"
	EditCaptionsJobParametersAutoCensorProfanityModeRemove EditCaptionsJobParametersAutoCensorProfanityMode = "remove"
	EditCaptionsJobParametersAutoCensorProfanityModeMask EditCaptionsJobParametersAutoCensorProfanityMode = "mask"
)

type EditCaptionsJobParametersAutoCensorProfanity struct {
	DetectionMethod *EditCaptionsJobParametersAutoCensorProfanityDetectionMethod `json:"detection_method,omitempty"`
	Mode *EditCaptionsJobParametersAutoCensorProfanityMode `json:"mode,omitempty"`
	AlwaysCensor []string `json:"always_censor,omitempty"`
	NeverCensor []string `json:"never_censor,omitempty"`
}

type EditCaptionsJobParametersReplacements struct {
	Find string `json:"find"`
	Replace string `json:"replace"`
	CaseSensitive *bool `json:"case_sensitive,omitempty"`
}

type EditCaptionsJobParameters struct {
	AssetId string `json:"asset_id"`
	TrackId string `json:"track_id"`
	AutoCensorProfanity *EditCaptionsJobParametersAutoCensorProfanity `json:"auto_censor_profanity,omitempty"`
	Replacements []EditCaptionsJobParametersReplacements `json:"replacements,omitempty"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
	DeleteOriginalTrack *bool `json:"delete_original_track,omitempty"`
	TrackNameSuffix *string `json:"track_name_suffix,omitempty"`
}

type EditCaptionsJobResponse struct {
	Data EditCaptionsJob `json:"data"`
}

type ErrorResponseError struct {
	Type string `json:"type"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error ErrorResponseError `json:"error"`
}

type FindBestThumbnailsBindingWorkflow string

const (
	FindBestThumbnailsBindingWorkflowFindBestThumbnails FindBestThumbnailsBindingWorkflow = "find-best-thumbnails"
)

type FindBestThumbnailsBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow FindBestThumbnailsBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params *FindBestThumbnailsBindingParameters `json:"params,omitempty"`
}

type FindBestThumbnailsBindingParameters struct {
	MaxThumbnails *int `json:"max_thumbnails,omitempty"`
	OutputSteering *FindBestThumbnailsOutputSteering `json:"output_steering,omitempty"`
}

type FindBestThumbnailsJobWorkflow string

const (
	FindBestThumbnailsJobWorkflowFindBestThumbnails FindBestThumbnailsJobWorkflow = "find-best-thumbnails"
)

type FindBestThumbnailsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow FindBestThumbnailsJobWorkflow `json:"workflow"`
	Parameters FindBestThumbnailsJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *FindBestThumbnailsJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type FindBestThumbnailsJobOutputsBestThumbnailsSubscores struct {
	Focus float64 `json:"focus"`
	FaceOrAction float64 `json:"face_or_action"`
	Composition float64 `json:"composition"`
	ContrastColor float64 `json:"contrast_color"`
	BrandFit float64 `json:"brand_fit"`
}

type FindBestThumbnailsJobOutputsBestThumbnails struct {
	TimestampMs int `json:"timestamp_ms"`
	Subscores FindBestThumbnailsJobOutputsBestThumbnailsSubscores `json:"subscores"`
	Overall float64 `json:"overall"`
	Description string `json:"description"`
	AltText *string `json:"alt_text,omitempty"`
}

type FindBestThumbnailsJobOutputs struct {
	BestThumbnails []FindBestThumbnailsJobOutputsBestThumbnails `json:"best_thumbnails"`
}

type FindBestThumbnailsJobParameters struct {
	AssetId string `json:"asset_id"`
	MaxThumbnails *int `json:"max_thumbnails,omitempty"`
	OutputSteering *FindBestThumbnailsOutputSteering `json:"output_steering,omitempty"`
}

type FindBestThumbnailsJobResponse struct {
	Data FindBestThumbnailsJob `json:"data"`
}

type FindBestThumbnailsOutputSteering struct {
	Scope *any `json:"scope,omitempty"`
	SelectionStrategy *FindBestThumbnailsSelectionStrategy `json:"selection_strategy,omitempty"`
	LookingFor *string `json:"looking_for,omitempty"`
	Audience *string `json:"audience,omitempty"`
	CampaignStyle *string `json:"campaign_style,omitempty"`
	ScoringPriorities []FindBestThumbnailsScoringPriority `json:"scoring_priorities,omitempty"`
}

type FindBestThumbnailsScoringPriority string

const (
	FindBestThumbnailsScoringPriorityFocus FindBestThumbnailsScoringPriority = "focus"
	FindBestThumbnailsScoringPriorityFaceOrAction FindBestThumbnailsScoringPriority = "face_or_action"
	FindBestThumbnailsScoringPriorityComposition FindBestThumbnailsScoringPriority = "composition"
	FindBestThumbnailsScoringPriorityContrastColor FindBestThumbnailsScoringPriority = "contrast_color"
	FindBestThumbnailsScoringPriorityBrandFit FindBestThumbnailsScoringPriority = "brand_fit"
)

type FindBestThumbnailsSelectionStrategy string

const (
	FindBestThumbnailsSelectionStrategyFaceOrAction FindBestThumbnailsSelectionStrategy = "face_or_action"
	FindBestThumbnailsSelectionStrategyCleanComposition FindBestThumbnailsSelectionStrategy = "clean_composition"
	FindBestThumbnailsSelectionStrategyHighContrast FindBestThumbnailsSelectionStrategy = "high_contrast"
	FindBestThumbnailsSelectionStrategyBrandSafe FindBestThumbnailsSelectionStrategy = "brand_safe"
	FindBestThumbnailsSelectionStrategyCampaignThumbnail FindBestThumbnailsSelectionStrategy = "campaign_thumbnail"
)

type FindKeyMomentsBindingWorkflow string

const (
	FindKeyMomentsBindingWorkflowFindKeyMoments FindKeyMomentsBindingWorkflow = "find-key-moments"
)

type FindKeyMomentsBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow FindKeyMomentsBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params *FindKeyMomentsBindingParameters `json:"params,omitempty"`
}

type FindKeyMomentsBindingParametersTargetDurationMs struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type FindKeyMomentsBindingParameters struct {
	MaxMoments *int `json:"max_moments,omitempty"`
	TargetDurationMs *FindKeyMomentsBindingParametersTargetDurationMs `json:"target_duration_ms,omitempty"`
	OutputSteering *FindKeyMomentsOutputSteering `json:"output_steering,omitempty"`
}

type FindKeyMomentsJobWorkflow string

const (
	FindKeyMomentsJobWorkflowFindKeyMoments FindKeyMomentsJobWorkflow = "find-key-moments"
)

type FindKeyMomentsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow FindKeyMomentsJobWorkflow `json:"workflow"`
	Parameters FindKeyMomentsJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *FindKeyMomentsJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type FindKeyMomentsJobOutputsMomentsCues struct {
	StartMs float64 `json:"start_ms"`
	EndMs float64 `json:"end_ms"`
	Text string `json:"text"`
}

type FindKeyMomentsJobOutputsMomentsNotableVisualConcepts struct {
	Concept string `json:"concept"`
	Score float64 `json:"score"`
	Rationale string `json:"rationale"`
}

type FindKeyMomentsJobOutputsMoments struct {
	StartMs float64 `json:"start_ms"`
	EndMs float64 `json:"end_ms"`
	Cues []FindKeyMomentsJobOutputsMomentsCues `json:"cues"`
	OverallScore float64 `json:"overall_score"`
	Title string `json:"title"`
	QuotableSegment *KeyMomentQuotableSegment `json:"quotable_segment,omitempty"`
	AudibleNarrative string `json:"audible_narrative"`
	NotableAudibleConcepts []string `json:"notable_audible_concepts"`
	VisualNarrative *string `json:"visual_narrative,omitempty"`
	NotableVisualConcepts []FindKeyMomentsJobOutputsMomentsNotableVisualConcepts `json:"notable_visual_concepts,omitempty"`
}

type FindKeyMomentsJobOutputs struct {
	Moments []FindKeyMomentsJobOutputsMoments `json:"moments"`
}

type FindKeyMomentsJobParametersTargetDurationMs struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type FindKeyMomentsJobParameters struct {
	AssetId string `json:"asset_id"`
	MaxMoments *int `json:"max_moments,omitempty"`
	TargetDurationMs *FindKeyMomentsJobParametersTargetDurationMs `json:"target_duration_ms,omitempty"`
	OutputSteering *FindKeyMomentsOutputSteering `json:"output_steering,omitempty"`
}

type FindKeyMomentsJobResponse struct {
	Data FindKeyMomentsJob `json:"data"`
}

type FindKeyMomentsOutputSteering struct {
	Scope *any `json:"scope,omitempty"`
	SelectionStrategy *KeyMomentsSelectionStrategy `json:"selection_strategy,omitempty"`
	TitleStyle *KeyMomentsTitleStyle `json:"title_style,omitempty"`
	Audience *string `json:"audience,omitempty"`
	BrandTerms *OutputSteeringBrandTerms `json:"brand_terms,omitempty"`
	TopicTaxonomy *any `json:"topic_taxonomy,omitempty"`
	RubricPriorities []KeyMomentsRubricPriority `json:"rubric_priorities,omitempty"`
}

type FindScenesBindingWorkflow string

const (
	FindScenesBindingWorkflowFindScenes FindScenesBindingWorkflow = "find-scenes"
)

type FindScenesBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow FindScenesBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params *FindScenesBindingParameters `json:"params,omitempty"`
}

type FindScenesBindingParameters struct {
	LanguageCode *string `json:"language_code,omitempty"`
	MinScenes *int `json:"min_scenes,omitempty"`
	MinSceneDurationMs *int `json:"min_scene_duration_ms,omitempty"`
	OutputSteering *FindScenesOutputSteering `json:"output_steering,omitempty"`
}

type FindScenesJobWorkflow string

const (
	FindScenesJobWorkflowFindScenes FindScenesJobWorkflow = "find-scenes"
)

type FindScenesJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow FindScenesJobWorkflow `json:"workflow"`
	Parameters FindScenesJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *FindScenesJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type FindScenesJobOutputsScenesCues struct {
	StartMs float64 `json:"start_ms"`
	EndMs float64 `json:"end_ms"`
	Text string `json:"text"`
}

type FindScenesJobOutputsScenesNotableVisualConcepts struct {
	Concept string `json:"concept"`
	Score float64 `json:"score"`
	Rationale string `json:"rationale"`
}

type FindScenesJobOutputsScenesShots struct {
	StartMs float64 `json:"start_ms"`
	EndMs float64 `json:"end_ms"`
	VisualDescription string `json:"visual_description"`
}

type FindScenesJobOutputsScenes struct {
	StartMs float64 `json:"start_ms"`
	EndMs float64 `json:"end_ms"`
	Title string `json:"title"`
	Cues []FindScenesJobOutputsScenesCues `json:"cues"`
	AudibleNarrative *string `json:"audible_narrative,omitempty"`
	BlendedNarrative *string `json:"blended_narrative,omitempty"`
	NotableAudibleConcepts []string `json:"notable_audible_concepts,omitempty"`
	VisualNarrative *string `json:"visual_narrative,omitempty"`
	NotableVisualConcepts []FindScenesJobOutputsScenesNotableVisualConcepts `json:"notable_visual_concepts,omitempty"`
	Shots []FindScenesJobOutputsScenesShots `json:"shots,omitempty"`
	ShotCount int `json:"shot_count"`
}

type FindScenesJobOutputs struct {
	Scenes []FindScenesJobOutputsScenes `json:"scenes"`
}

type FindScenesJobParameters struct {
	AssetId string `json:"asset_id"`
	LanguageCode *string `json:"language_code,omitempty"`
	MinScenes *int `json:"min_scenes,omitempty"`
	MinSceneDurationMs *int `json:"min_scene_duration_ms,omitempty"`
	OutputSteering *FindScenesOutputSteering `json:"output_steering,omitempty"`
}

type FindScenesJobResponse struct {
	Data FindScenesJob `json:"data"`
}

type FindScenesNarrationDetail string

const (
	FindScenesNarrationDetailConcise FindScenesNarrationDetail = "concise"
	FindScenesNarrationDetailBalanced FindScenesNarrationDetail = "balanced"
	FindScenesNarrationDetailDetailed FindScenesNarrationDetail = "detailed"
)

type FindScenesOutputSteering struct {
	Scope *OutputSteeringScope `json:"scope,omitempty"`
	SegmentationStrategy *FindScenesSegmentationStrategy `json:"segmentation_strategy,omitempty"`
	TitleStyle *FindScenesTitleStyle `json:"title_style,omitempty"`
	NarrationDetail *FindScenesNarrationDetail `json:"narration_detail,omitempty"`
	Audience *string `json:"audience,omitempty"`
	BrandTerms *any `json:"brand_terms,omitempty"`
	TopicTaxonomy *OutputSteeringTaxonomy `json:"topic_taxonomy,omitempty"`
}

type FindScenesSegmentationStrategy string

const (
	FindScenesSegmentationStrategyEditorialBeats FindScenesSegmentationStrategy = "editorial_beats"
	FindScenesSegmentationStrategyTopicChanges FindScenesSegmentationStrategy = "topic_changes"
	FindScenesSegmentationStrategyVisualTransitions FindScenesSegmentationStrategy = "visual_transitions"
	FindScenesSegmentationStrategyActionProgression FindScenesSegmentationStrategy = "action_progression"
	FindScenesSegmentationStrategyInstructionalSteps FindScenesSegmentationStrategy = "instructional_steps"
)

type FindScenesTitleStyle string

const (
	FindScenesTitleStyleDescriptive FindScenesTitleStyle = "descriptive"
	FindScenesTitleStyleEditorial FindScenesTitleStyle = "editorial"
	FindScenesTitleStyleSearchOptimized FindScenesTitleStyle = "search_optimized"
	FindScenesTitleStyleAccessibility FindScenesTitleStyle = "accessibility"
)

type GenerateChaptersBindingWorkflow string

const (
	GenerateChaptersBindingWorkflowGenerateChapters GenerateChaptersBindingWorkflow = "generate-chapters"
)

type GenerateChaptersBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow GenerateChaptersBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params *GenerateChaptersBindingParameters `json:"params,omitempty"`
}

type GenerateChaptersBindingParametersPromptOverrides struct {
	Task *string `json:"task,omitempty"`
	OutputFormat *string `json:"output_format,omitempty"`
	ChapterGuidelines *string `json:"chapter_guidelines,omitempty"`
	TitleGuidelines *string `json:"title_guidelines,omitempty"`
}

type GenerateChaptersBindingParameters struct {
	LanguageCode *string `json:"language_code,omitempty"`
	OutputLanguageCode *string `json:"output_language_code,omitempty"`
	OutputSteering *GenerateChaptersOutputSteering `json:"output_steering,omitempty"`
	PromptOverrides *GenerateChaptersBindingParametersPromptOverrides `json:"prompt_overrides,omitempty"`
}

type GenerateChaptersJobWorkflow string

const (
	GenerateChaptersJobWorkflowGenerateChapters GenerateChaptersJobWorkflow = "generate-chapters"
)

type GenerateChaptersJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow GenerateChaptersJobWorkflow `json:"workflow"`
	Parameters GenerateChaptersJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *GenerateChaptersJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type GenerateChaptersJobOutputsChapters struct {
	StartTime float64 `json:"start_time"`
	Title string `json:"title"`
}

type GenerateChaptersJobOutputs struct {
	Chapters []GenerateChaptersJobOutputsChapters `json:"chapters"`
}

type GenerateChaptersJobParametersPromptOverrides struct {
	Task *string `json:"task,omitempty"`
	OutputFormat *string `json:"output_format,omitempty"`
	ChapterGuidelines *string `json:"chapter_guidelines,omitempty"`
	TitleGuidelines *string `json:"title_guidelines,omitempty"`
}

type GenerateChaptersJobParameters struct {
	AssetId string `json:"asset_id"`
	LanguageCode *string `json:"language_code,omitempty"`
	OutputLanguageCode *string `json:"output_language_code,omitempty"`
	OutputSteering *GenerateChaptersOutputSteering `json:"output_steering,omitempty"`
	PromptOverrides *GenerateChaptersJobParametersPromptOverrides `json:"prompt_overrides,omitempty"`
}

type GenerateChaptersJobResponse struct {
	Data GenerateChaptersJob `json:"data"`
}

type GenerateChaptersOutputSteering struct {
	ChapterStyle *ChapterStyle `json:"chapter_style,omitempty"`
	ChapterGranularity *ChapterGranularity `json:"chapter_granularity,omitempty"`
	Audience *string `json:"audience,omitempty"`
	BrandTerms *OutputSteeringBrandTerms `json:"brand_terms,omitempty"`
}

type GenerateEngagementInsightsBindingWorkflow string

const (
	GenerateEngagementInsightsBindingWorkflowGenerateEngagementInsights GenerateEngagementInsightsBindingWorkflow = "generate-engagement-insights"
)

type GenerateEngagementInsightsBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow GenerateEngagementInsightsBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params *GenerateEngagementInsightsBindingParameters `json:"params,omitempty"`
}

type GenerateEngagementInsightsBindingParameters map[string]any

type GenerateEngagementInsightsJobWorkflow string

const (
	GenerateEngagementInsightsJobWorkflowGenerateEngagementInsights GenerateEngagementInsightsJobWorkflow = "generate-engagement-insights"
)

type GenerateEngagementInsightsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow GenerateEngagementInsightsJobWorkflow `json:"workflow"`
	Parameters GenerateEngagementInsightsJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *GenerateEngagementInsightsJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type GenerateEngagementInsightsJobOutputsMomentInsights struct {
	StartMs float64 `json:"start_ms"`
	EndMs float64 `json:"end_ms"`
	EngagementScore float64 `json:"engagement_score"`
	Insight string `json:"insight"`
}

type GenerateEngagementInsightsJobOutputsOverallInsight struct {
	Summary string `json:"summary"`
	Trends []string `json:"trends"`
}

type GenerateEngagementInsightsJobOutputs struct {
	MomentInsights []GenerateEngagementInsightsJobOutputsMomentInsights `json:"moment_insights"`
	OverallInsight GenerateEngagementInsightsJobOutputsOverallInsight `json:"overall_insight"`
}

type GenerateEngagementInsightsJobParameters struct {
	AssetId string `json:"asset_id"`
}

type GenerateEngagementInsightsJobResponse struct {
	Data GenerateEngagementInsightsJob `json:"data"`
}

type GeneratePremiumCaptionsBindingWorkflow string

const (
	GeneratePremiumCaptionsBindingWorkflowGeneratePremiumCaptions GeneratePremiumCaptionsBindingWorkflow = "generate-premium-captions"
)

type GeneratePremiumCaptionsBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow GeneratePremiumCaptionsBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params *GeneratePremiumCaptionsBindingParameters `json:"params,omitempty"`
}

type GeneratePremiumCaptionsBindingParameters struct {
	LanguageCode *string `json:"language_code,omitempty"`
	ReplaceExisting *bool `json:"replace_existing,omitempty"`
	TrackName *string `json:"track_name,omitempty"`
	IncludeSpeakers *bool `json:"include_speakers,omitempty"`
	IncludeWords *bool `json:"include_words,omitempty"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
	Phrases *GeneratePremiumCaptionsPhrases `json:"phrases,omitempty"`
}

type GeneratePremiumCaptionsJobWorkflow string

const (
	GeneratePremiumCaptionsJobWorkflowGeneratePremiumCaptions GeneratePremiumCaptionsJobWorkflow = "generate-premium-captions"
)

type GeneratePremiumCaptionsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow GeneratePremiumCaptionsJobWorkflow `json:"workflow"`
	Parameters GeneratePremiumCaptionsJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *GeneratePremiumCaptionsJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type GeneratePremiumCaptionsJobOutputs struct {
	TrackId *string `json:"track_id,omitempty"`
	LanguageCode string `json:"language_code"`
	TemporarySrtUrl *string `json:"temporary_srt_url,omitempty"`
	TemporaryWordsUrl *string `json:"temporary_words_url,omitempty"`
	ReplacedTrackId *string `json:"replaced_track_id,omitempty"`
}

type GeneratePremiumCaptionsJobParameters struct {
	AssetId string `json:"asset_id"`
	LanguageCode *string `json:"language_code,omitempty"`
	ReplaceExisting *bool `json:"replace_existing,omitempty"`
	TrackName *string `json:"track_name,omitempty"`
	IncludeSpeakers *bool `json:"include_speakers,omitempty"`
	IncludeWords *bool `json:"include_words,omitempty"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
	Phrases *GeneratePremiumCaptionsPhrases `json:"phrases,omitempty"`
}

type GeneratePremiumCaptionsJobResponse struct {
	Data GeneratePremiumCaptionsJob `json:"data"`
}

type GeneratePremiumCaptionsPhrases []string

type JobDirectiveContext struct {
	Id string `json:"id"`
	RunId string `json:"run_id"`
}

type JobError struct {
	Type string `json:"type"`
	Message string `json:"message"`
	Retryable *bool `json:"retryable,omitempty"`
}

type JobStatus string

const (
	JobStatusPending JobStatus = "pending"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted JobStatus = "completed"
	JobStatusErrored JobStatus = "errored"
	JobStatusCancelled JobStatus = "cancelled"
)

type JobSummaryWorkflow string

const (
	JobSummaryWorkflowSummarize JobSummaryWorkflow = "summarize"
	JobSummaryWorkflowModerate JobSummaryWorkflow = "moderate"
	JobSummaryWorkflowGenerateChapters JobSummaryWorkflow = "generate-chapters"
	JobSummaryWorkflowFindScenes JobSummaryWorkflow = "find-scenes"
	JobSummaryWorkflowEditCaptions JobSummaryWorkflow = "edit-captions"
	JobSummaryWorkflowTranslateCaptions JobSummaryWorkflow = "translate-captions"
	JobSummaryWorkflowTranslateAudio JobSummaryWorkflow = "translate-audio"
	JobSummaryWorkflowAskQuestions JobSummaryWorkflow = "ask-questions"
	JobSummaryWorkflowFindKeyMoments JobSummaryWorkflow = "find-key-moments"
	JobSummaryWorkflowGenerateEngagementInsights JobSummaryWorkflow = "generate-engagement-insights"
	JobSummaryWorkflowGeneratePremiumCaptions JobSummaryWorkflow = "generate-premium-captions"
	JobSummaryWorkflowFindBestThumbnails JobSummaryWorkflow = "find-best-thumbnails"
)

type JobSummaryLinksSelf struct {
	Href string `json:"href"`
}

type JobSummaryLinks struct {
	Self JobSummaryLinksSelf `json:"self"`
}

type JobSummary struct {
	Id string `json:"id"`
	Workflow JobSummaryWorkflow `json:"workflow"`
	Status JobStatus `json:"status"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Links JobSummaryLinks `json:"_links"`
}

type KeyMomentQuotableSegment struct {
	StartMs float64 `json:"start_ms"`
	Text string `json:"text"`
}

type KeyMomentsRubricPriority string

const (
	KeyMomentsRubricPriorityClarityInIsolation KeyMomentsRubricPriority = "clarity_in_isolation"
	KeyMomentsRubricPriorityEmotionalIntensity KeyMomentsRubricPriority = "emotional_intensity"
	KeyMomentsRubricPriorityNovelty KeyMomentsRubricPriority = "novelty"
	KeyMomentsRubricPrioritySoundbiteQuality KeyMomentsRubricPriority = "soundbite_quality"
)

type KeyMomentsSelectionStrategy string

const (
	KeyMomentsSelectionStrategyStandaloneHooks KeyMomentsSelectionStrategy = "standalone_hooks"
	KeyMomentsSelectionStrategyEducationalTakeaways KeyMomentsSelectionStrategy = "educational_takeaways"
	KeyMomentsSelectionStrategyStoryBeats KeyMomentsSelectionStrategy = "story_beats"
	KeyMomentsSelectionStrategyProductMoments KeyMomentsSelectionStrategy = "product_moments"
	KeyMomentsSelectionStrategySpeakerHighlights KeyMomentsSelectionStrategy = "speaker_highlights"
)

type KeyMomentsTitleStyle string

const (
	KeyMomentsTitleStyleDescriptive KeyMomentsTitleStyle = "descriptive"
	KeyMomentsTitleStylePunchy KeyMomentsTitleStyle = "punchy"
	KeyMomentsTitleStyleEducational KeyMomentsTitleStyle = "educational"
	KeyMomentsTitleStyleSocial KeyMomentsTitleStyle = "social"
)

type ListJobsResponse struct {
	Data []JobSummary `json:"data"`
	TotalRowCount int `json:"total_row_count"`
}

type ModerateBindingWorkflow string

const (
	ModerateBindingWorkflowModerate ModerateBindingWorkflow = "moderate"
)

type ModerateBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow ModerateBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params *ModerateBindingParameters `json:"params,omitempty"`
}

type ModerateBindingParametersThresholds struct {
	Sexual *float64 `json:"sexual,omitempty"`
	Violence *float64 `json:"violence,omitempty"`
}

type ModerateBindingParameters struct {
	LanguageCode *string `json:"language_code,omitempty"`
	Thresholds *ModerateBindingParametersThresholds `json:"thresholds,omitempty"`
	SamplingInterval *int `json:"sampling_interval,omitempty"`
	MaxSamples *int `json:"max_samples,omitempty"`
	OnFlagged *ActionOnFlagged `json:"on_flagged,omitempty"`
}

type ModerateJobWorkflow string

const (
	ModerateJobWorkflowModerate ModerateJobWorkflow = "moderate"
)

type ModerateJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow ModerateJobWorkflow `json:"workflow"`
	Parameters ModerateJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *ModerateJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type ModerateJobOutputsThumbnailScores struct {
	Time *float64 `json:"time,omitempty"`
	Sexual float64 `json:"sexual"`
	Violence float64 `json:"violence"`
}

type ModerateJobOutputsMaxScores struct {
	Sexual float64 `json:"sexual"`
	Violence float64 `json:"violence"`
}

type ModerateJobOutputsFlaggedActionAction string

const (
	ModerateJobOutputsFlaggedActionActionDeletePlaybackIds ModerateJobOutputsFlaggedActionAction = "delete_playback_ids"
)

type ModerateJobOutputsFlaggedAction struct {
	Action ModerateJobOutputsFlaggedActionAction `json:"action"`
	DeletedPlaybackIds []string `json:"deleted_playback_ids"`
}

type ModerateJobOutputs struct {
	ThumbnailScores []ModerateJobOutputsThumbnailScores `json:"thumbnail_scores"`
	MaxScores ModerateJobOutputsMaxScores `json:"max_scores"`
	ExceedsThreshold bool `json:"exceeds_threshold"`
	FlaggedAction *ModerateJobOutputsFlaggedAction `json:"flagged_action,omitempty"`
}

type ModerateJobParametersThresholds struct {
	Sexual *float64 `json:"sexual,omitempty"`
	Violence *float64 `json:"violence,omitempty"`
}

type ModerateJobParameters struct {
	AssetId string `json:"asset_id"`
	LanguageCode *string `json:"language_code,omitempty"`
	Thresholds *ModerateJobParametersThresholds `json:"thresholds,omitempty"`
	SamplingInterval *int `json:"sampling_interval,omitempty"`
	MaxSamples *int `json:"max_samples,omitempty"`
	OnFlagged *ActionOnFlagged `json:"on_flagged,omitempty"`
}

type ModerateJobResponse struct {
	Data ModerateJob `json:"data"`
}

type NodeState any

type NodeStateDispatchedStatus string

const (
	NodeStateDispatchedStatusDispatched NodeStateDispatchedStatus = "dispatched"
)

type NodeStateDispatchedWorkflowName string

const (
	NodeStateDispatchedWorkflowNameSummarize NodeStateDispatchedWorkflowName = "summarize"
	NodeStateDispatchedWorkflowNameModerate NodeStateDispatchedWorkflowName = "moderate"
	NodeStateDispatchedWorkflowNameGenerateChapters NodeStateDispatchedWorkflowName = "generate-chapters"
	NodeStateDispatchedWorkflowNameFindScenes NodeStateDispatchedWorkflowName = "find-scenes"
	NodeStateDispatchedWorkflowNameEditCaptions NodeStateDispatchedWorkflowName = "edit-captions"
	NodeStateDispatchedWorkflowNameTranslateCaptions NodeStateDispatchedWorkflowName = "translate-captions"
	NodeStateDispatchedWorkflowNameTranslateAudio NodeStateDispatchedWorkflowName = "translate-audio"
	NodeStateDispatchedWorkflowNameAskQuestions NodeStateDispatchedWorkflowName = "ask-questions"
	NodeStateDispatchedWorkflowNameFindKeyMoments NodeStateDispatchedWorkflowName = "find-key-moments"
	NodeStateDispatchedWorkflowNameGenerateEngagementInsights NodeStateDispatchedWorkflowName = "generate-engagement-insights"
	NodeStateDispatchedWorkflowNameGeneratePremiumCaptions NodeStateDispatchedWorkflowName = "generate-premium-captions"
	NodeStateDispatchedWorkflowNameFindBestThumbnails NodeStateDispatchedWorkflowName = "find-best-thumbnails"
)

type NodeStateDispatched struct {
	ReferenceId string `json:"reference_id"`
	Status NodeStateDispatchedStatus `json:"status"`
	WorkflowName NodeStateDispatchedWorkflowName `json:"workflow_name"`
	JobId string `json:"job_id"`
}

type NodeStateFailedStatus string

const (
	NodeStateFailedStatusFailed NodeStateFailedStatus = "failed"
)

type NodeStateFailed struct {
	ReferenceId string `json:"reference_id"`
	Status NodeStateFailedStatus `json:"status"`
	Reason string `json:"reason"`
}

type NodeStateWaitingForResourcesStatus string

const (
	NodeStateWaitingForResourcesStatusWaitingForResources NodeStateWaitingForResourcesStatus = "waiting_for_resources"
)

type NodeStateWaitingForResourcesWorkflowName string

const (
	NodeStateWaitingForResourcesWorkflowNameSummarize NodeStateWaitingForResourcesWorkflowName = "summarize"
	NodeStateWaitingForResourcesWorkflowNameModerate NodeStateWaitingForResourcesWorkflowName = "moderate"
	NodeStateWaitingForResourcesWorkflowNameGenerateChapters NodeStateWaitingForResourcesWorkflowName = "generate-chapters"
	NodeStateWaitingForResourcesWorkflowNameFindScenes NodeStateWaitingForResourcesWorkflowName = "find-scenes"
	NodeStateWaitingForResourcesWorkflowNameEditCaptions NodeStateWaitingForResourcesWorkflowName = "edit-captions"
	NodeStateWaitingForResourcesWorkflowNameTranslateCaptions NodeStateWaitingForResourcesWorkflowName = "translate-captions"
	NodeStateWaitingForResourcesWorkflowNameTranslateAudio NodeStateWaitingForResourcesWorkflowName = "translate-audio"
	NodeStateWaitingForResourcesWorkflowNameAskQuestions NodeStateWaitingForResourcesWorkflowName = "ask-questions"
	NodeStateWaitingForResourcesWorkflowNameFindKeyMoments NodeStateWaitingForResourcesWorkflowName = "find-key-moments"
	NodeStateWaitingForResourcesWorkflowNameGenerateEngagementInsights NodeStateWaitingForResourcesWorkflowName = "generate-engagement-insights"
	NodeStateWaitingForResourcesWorkflowNameGeneratePremiumCaptions NodeStateWaitingForResourcesWorkflowName = "generate-premium-captions"
	NodeStateWaitingForResourcesWorkflowNameFindBestThumbnails NodeStateWaitingForResourcesWorkflowName = "find-best-thumbnails"
)

type NodeStateWaitingForResources struct {
	ReferenceId string `json:"reference_id"`
	Status NodeStateWaitingForResourcesStatus `json:"status"`
	WorkflowName NodeStateWaitingForResourcesWorkflowName `json:"workflow_name"`
}

type NodeStateWaitingForSourceWorkflowStatus string

const (
	NodeStateWaitingForSourceWorkflowStatusWaitingForSourceWorkflow NodeStateWaitingForSourceWorkflowStatus = "waiting_for_source_workflow"
)

type NodeStateWaitingForSourceWorkflowWorkflowName string

const (
	NodeStateWaitingForSourceWorkflowWorkflowNameSummarize NodeStateWaitingForSourceWorkflowWorkflowName = "summarize"
	NodeStateWaitingForSourceWorkflowWorkflowNameModerate NodeStateWaitingForSourceWorkflowWorkflowName = "moderate"
	NodeStateWaitingForSourceWorkflowWorkflowNameGenerateChapters NodeStateWaitingForSourceWorkflowWorkflowName = "generate-chapters"
	NodeStateWaitingForSourceWorkflowWorkflowNameFindScenes NodeStateWaitingForSourceWorkflowWorkflowName = "find-scenes"
	NodeStateWaitingForSourceWorkflowWorkflowNameEditCaptions NodeStateWaitingForSourceWorkflowWorkflowName = "edit-captions"
	NodeStateWaitingForSourceWorkflowWorkflowNameTranslateCaptions NodeStateWaitingForSourceWorkflowWorkflowName = "translate-captions"
	NodeStateWaitingForSourceWorkflowWorkflowNameTranslateAudio NodeStateWaitingForSourceWorkflowWorkflowName = "translate-audio"
	NodeStateWaitingForSourceWorkflowWorkflowNameAskQuestions NodeStateWaitingForSourceWorkflowWorkflowName = "ask-questions"
	NodeStateWaitingForSourceWorkflowWorkflowNameFindKeyMoments NodeStateWaitingForSourceWorkflowWorkflowName = "find-key-moments"
	NodeStateWaitingForSourceWorkflowWorkflowNameGenerateEngagementInsights NodeStateWaitingForSourceWorkflowWorkflowName = "generate-engagement-insights"
	NodeStateWaitingForSourceWorkflowWorkflowNameGeneratePremiumCaptions NodeStateWaitingForSourceWorkflowWorkflowName = "generate-premium-captions"
	NodeStateWaitingForSourceWorkflowWorkflowNameFindBestThumbnails NodeStateWaitingForSourceWorkflowWorkflowName = "find-best-thumbnails"
)

type NodeStateWaitingForSourceWorkflow struct {
	ReferenceId string `json:"reference_id"`
	Status NodeStateWaitingForSourceWorkflowStatus `json:"status"`
	WorkflowName NodeStateWaitingForSourceWorkflowWorkflowName `json:"workflow_name"`
	SourceWorkflows []string `json:"source_workflows"`
}

type OutputSteeringBrandTerms []string

type OutputSteeringScope struct {
	StartTime *float64 `json:"start_time,omitempty"`
	EndTime *float64 `json:"end_time,omitempty"`
}

type OutputSteeringTaxonomy struct {
	Name *string `json:"name,omitempty"`
	Values []OutputSteeringTaxonomyValue `json:"values"`
	AllowOther bool `json:"allow_other"`
}

type OutputSteeringTaxonomyValue struct {
	Label string `json:"label"`
	Description *string `json:"description,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
}

type Resources struct {
	Assets []SlimlineAsset `json:"assets"`
}

type RunDirectiveRequest struct {
	AssetId string `json:"asset_id"`
}

type ShotsResourceDeclarationType string

const (
	ShotsResourceDeclarationTypeVideoAssetShots ShotsResourceDeclarationType = "video.asset.shots"
)

type ShotsResourceDeclaration struct {
	ReferenceId string `json:"reference_id"`
	Type ShotsResourceDeclarationType `json:"type"`
	Source *Source `json:"source,omitempty"`
}

type SlimlineAssetMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type SlimlineAssetLinksSelf struct {
	Href string `json:"href"`
}

type SlimlineAssetLinks struct {
	Self SlimlineAssetLinksSelf `json:"self"`
}

type SlimlineAsset struct {
	Id string `json:"id"`
	Meta *SlimlineAssetMeta `json:"meta,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Links SlimlineAssetLinks `json:"_links"`
}

type Source any

type SourceExternalVia string

const (
	SourceExternalViaExternal SourceExternalVia = "external"
)

type SourceExternal struct {
	Via SourceExternalVia `json:"via"`
}

type SourceMuxApi any

type SourceMuxApiCreateTrackVia string

const (
	SourceMuxApiCreateTrackViaMuxApi SourceMuxApiCreateTrackVia = "mux_api"
)

type SourceMuxApiCreateTrackAction string

const (
	SourceMuxApiCreateTrackActionCreateTrack SourceMuxApiCreateTrackAction = "create_track"
)

type SourceMuxApiCreateTrack struct {
	Via SourceMuxApiCreateTrackVia `json:"via"`
	Action SourceMuxApiCreateTrackAction `json:"action"`
	Params SourceMuxApiCreateTrackParams `json:"params"`
}

type SourceMuxApiCreateTrackParamsType string

const (
	SourceMuxApiCreateTrackParamsTypeText SourceMuxApiCreateTrackParamsType = "text"
	SourceMuxApiCreateTrackParamsTypeAudio SourceMuxApiCreateTrackParamsType = "audio"
)

type SourceMuxApiCreateTrackParams struct {
	Url string `json:"url"`
	LanguageCode string `json:"language_code"`
	Type SourceMuxApiCreateTrackParamsType `json:"type"`
}

type SourceMuxApiGenerateSubtitlesVia string

const (
	SourceMuxApiGenerateSubtitlesViaMuxApi SourceMuxApiGenerateSubtitlesVia = "mux_api"
)

type SourceMuxApiGenerateSubtitlesAction string

const (
	SourceMuxApiGenerateSubtitlesActionGenerateSubtitles SourceMuxApiGenerateSubtitlesAction = "generate_subtitles"
)

type SourceMuxApiGenerateSubtitles struct {
	Via SourceMuxApiGenerateSubtitlesVia `json:"via"`
	Action SourceMuxApiGenerateSubtitlesAction `json:"action"`
	Params *SourceMuxApiGenerateSubtitlesParams `json:"params,omitempty"`
}

type SourceMuxApiGenerateSubtitlesParams struct {
	LanguageCode *string `json:"language_code,omitempty"`
	SourceAudioLanguage *string `json:"source_audio_language,omitempty"`
}

type SourceMuxApiRequestShotsVia string

const (
	SourceMuxApiRequestShotsViaMuxApi SourceMuxApiRequestShotsVia = "mux_api"
)

type SourceMuxApiRequestShotsAction string

const (
	SourceMuxApiRequestShotsActionRequestShots SourceMuxApiRequestShotsAction = "request_shots"
)

type SourceMuxApiRequestShots struct {
	Via SourceMuxApiRequestShotsVia `json:"via"`
	Action SourceMuxApiRequestShotsAction `json:"action"`
	Params *SourceMuxApiRequestShotsParams `json:"params,omitempty"`
}

type SourceMuxApiRequestShotsParamsImageSource string

const (
	SourceMuxApiRequestShotsParamsImageSourceCreateStoryboards SourceMuxApiRequestShotsParamsImageSource = "create_storyboards"
	SourceMuxApiRequestShotsParamsImageSourceUseShotMidpoint SourceMuxApiRequestShotsParamsImageSource = "use_shot_midpoint"
)

type SourceMuxApiRequestShotsParams struct {
	ImageSource *SourceMuxApiRequestShotsParamsImageSource `json:"image_source,omitempty"`
}

type SourceRequiredVia string

const (
	SourceRequiredViaRequired SourceRequiredVia = "required"
)

type SourceRequired struct {
	Via SourceRequiredVia `json:"via"`
}

type SourceWorkflowVia string

const (
	SourceWorkflowViaWorkflow SourceWorkflowVia = "workflow"
)

type SourceWorkflow struct {
	Via SourceWorkflowVia `json:"via"`
	Binding string `json:"binding"`
}

type SummarizeBindingWorkflow string

const (
	SummarizeBindingWorkflowSummarize SummarizeBindingWorkflow = "summarize"
)

type SummarizeBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow SummarizeBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params *SummarizeBindingParameters `json:"params,omitempty"`
}

type SummarizeBindingParametersTone string

const (
	SummarizeBindingParametersToneNeutral SummarizeBindingParametersTone = "neutral"
	SummarizeBindingParametersTonePlayful SummarizeBindingParametersTone = "playful"
	SummarizeBindingParametersToneProfessional SummarizeBindingParametersTone = "professional"
)

type SummarizeBindingParametersPromptOverrides struct {
	Task *string `json:"task,omitempty"`
	Title *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Keywords *string `json:"keywords,omitempty"`
	QualityGuidelines *string `json:"quality_guidelines,omitempty"`
}

type SummarizeBindingParameters struct {
	Tone *SummarizeBindingParametersTone `json:"tone,omitempty"`
	OutputSteering *SummarizeOutputSteering `json:"output_steering,omitempty"`
	PromptOverrides *SummarizeBindingParametersPromptOverrides `json:"prompt_overrides,omitempty"`
	TitleLength *int `json:"title_length,omitempty"`
	DescriptionLength *int `json:"description_length,omitempty"`
	TagCount *int `json:"tag_count,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	OutputLanguageCode *string `json:"output_language_code,omitempty"`
	UpdateAssetMeta *bool `json:"update_asset_meta,omitempty"`
}

type SummarizeJobWorkflow string

const (
	SummarizeJobWorkflowSummarize SummarizeJobWorkflow = "summarize"
)

type SummarizeJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow SummarizeJobWorkflow `json:"workflow"`
	Parameters SummarizeJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *SummarizeJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type SummarizeJobOutputs struct {
	Title string `json:"title"`
	Description string `json:"description"`
	Tags []string `json:"tags"`
}

type SummarizeJobParametersTone string

const (
	SummarizeJobParametersToneNeutral SummarizeJobParametersTone = "neutral"
	SummarizeJobParametersTonePlayful SummarizeJobParametersTone = "playful"
	SummarizeJobParametersToneProfessional SummarizeJobParametersTone = "professional"
)

type SummarizeJobParametersPromptOverrides struct {
	Task *string `json:"task,omitempty"`
	Title *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Keywords *string `json:"keywords,omitempty"`
	QualityGuidelines *string `json:"quality_guidelines,omitempty"`
}

type SummarizeJobParameters struct {
	AssetId string `json:"asset_id"`
	Tone *SummarizeJobParametersTone `json:"tone,omitempty"`
	OutputSteering *SummarizeOutputSteering `json:"output_steering,omitempty"`
	PromptOverrides *SummarizeJobParametersPromptOverrides `json:"prompt_overrides,omitempty"`
	TitleLength *int `json:"title_length,omitempty"`
	DescriptionLength *int `json:"description_length,omitempty"`
	TagCount *int `json:"tag_count,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	OutputLanguageCode *string `json:"output_language_code,omitempty"`
	UpdateAssetMeta *bool `json:"update_asset_meta,omitempty"`
}

type SummarizeJobResponse struct {
	Data SummarizeJob `json:"data"`
}

type SummarizeOutputSteering struct {
	TagTaxonomy *SummaryTagTaxonomy `json:"tag_taxonomy,omitempty"`
	SummaryStyle *SummaryStyle `json:"summary_style,omitempty"`
	Audience *string `json:"audience,omitempty"`
	BrandTerms *OutputSteeringBrandTerms `json:"brand_terms,omitempty"`
}

type SummaryStyle string

const (
	SummaryStyleConcise SummaryStyle = "concise"
	SummaryStyleDetailed SummaryStyle = "detailed"
	SummaryStyleEditorial SummaryStyle = "editorial"
)

type SummaryTagTaxonomyValues struct {
	Label string `json:"label"`
	Description *string `json:"description,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
}

type SummaryTagTaxonomy struct {
	Name *string `json:"name,omitempty"`
	Values []SummaryTagTaxonomyValues `json:"values"`
	AllowOther bool `json:"allow_other"`
}

type TrackResourceDeclarationType string

const (
	TrackResourceDeclarationTypeVideoAssetTrack TrackResourceDeclarationType = "video.asset.track"
)

type TrackResourceDeclarationKind string

const (
	TrackResourceDeclarationKindCaption TrackResourceDeclarationKind = "caption"
	TrackResourceDeclarationKindAudio TrackResourceDeclarationKind = "audio"
)

type TrackResourceDeclaration struct {
	ReferenceId string `json:"reference_id"`
	Type TrackResourceDeclarationType `json:"type"`
	Kind TrackResourceDeclarationKind `json:"kind"`
	Language *string `json:"language,omitempty"`
	Source *Source `json:"source,omitempty"`
}

type TranslateAudioBindingWorkflow string

const (
	TranslateAudioBindingWorkflowTranslateAudio TranslateAudioBindingWorkflow = "translate-audio"
)

type TranslateAudioBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow TranslateAudioBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params TranslateAudioBindingParameters `json:"params"`
}

type TranslateAudioBindingParameters struct {
	ToLanguageCode string `json:"to_language_code"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
}

type TranslateAudioJobWorkflow string

const (
	TranslateAudioJobWorkflowTranslateAudio TranslateAudioJobWorkflow = "translate-audio"
)

type TranslateAudioJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow TranslateAudioJobWorkflow `json:"workflow"`
	Parameters TranslateAudioJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *TranslateAudioJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type TranslateAudioJobOutputs struct {
	UploadedTrackId *string `json:"uploaded_track_id,omitempty"`
	TemporaryAudioUrl *string `json:"temporary_audio_url,omitempty"`
}

type TranslateAudioJobParameters struct {
	AssetId string `json:"asset_id"`
	ToLanguageCode string `json:"to_language_code"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
}

type TranslateAudioJobResponse struct {
	Data TranslateAudioJob `json:"data"`
}

type TranslateCaptionsBindingWorkflow string

const (
	TranslateCaptionsBindingWorkflowTranslateCaptions TranslateCaptionsBindingWorkflow = "translate-captions"
)

type TranslateCaptionsBinding struct {
	ReferenceId string `json:"reference_id"`
	Workflow TranslateCaptionsBindingWorkflow `json:"workflow"`
	Inputs []string `json:"inputs,omitempty"`
	Params TranslateCaptionsBindingParameters `json:"params"`
}

type TranslateCaptionsBindingParameters struct {
	ToLanguageCode string `json:"to_language_code"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
}

type TranslateCaptionsJobWorkflow string

const (
	TranslateCaptionsJobWorkflowTranslateCaptions TranslateCaptionsJobWorkflow = "translate-captions"
)

type TranslateCaptionsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *JobDirectiveContext `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow TranslateCaptionsJobWorkflow `json:"workflow"`
	Parameters TranslateCaptionsJobParameters `json:"parameters"`
	Status JobStatus `json:"status"`
	Outputs *TranslateCaptionsJobOutputs `json:"outputs,omitempty"`
	Errors []JobError `json:"errors,omitempty"`
	Resources *Resources `json:"resources,omitempty"`
}

type TranslateCaptionsJobOutputs struct {
	UploadedTrackId *string `json:"uploaded_track_id,omitempty"`
	TemporaryVttUrl *string `json:"temporary_vtt_url,omitempty"`
}

type TranslateCaptionsJobParameters struct {
	AssetId string `json:"asset_id"`
	TrackId string `json:"track_id"`
	ToLanguageCode string `json:"to_language_code"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
}

type TranslateCaptionsJobResponse struct {
	Data TranslateCaptionsJob `json:"data"`
}

type WorkflowBinding any

type RateLimitedResponse struct {
	Errors []string `json:"errors"`
}

type UnauthorizedResponseError struct {
	Type string `json:"type"`
	Messages []string `json:"messages"`
}

type UnauthorizedResponse struct {
	Error UnauthorizedResponseError `json:"error"`
}

type PlaybackErrorResponseError struct {
	Message string `json:"message"`
	Messages []string `json:"messages,omitempty"`
	Type *string `json:"type,omitempty"`
	Code *int32 `json:"code,omitempty"`
}

type PlaybackErrorResponse struct {
	Error *PlaybackErrorResponseError `json:"error,omitempty"`
	Code *int32 `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}

type StatsCountsResponse struct {
	Data StatsCounts `json:"data"`
}

type StatsCounts struct {
	Views *any `json:"views,omitempty"`
	Viewers *any `json:"viewers,omitempty"`
	UpdatedAt *any `json:"updated_at,omitempty"`
}

type StatsCountsErrorResponse struct {
	Error StatsCountsError `json:"error"`
}

type StatsCountsError struct {
	Type *any `json:"type,omitempty"`
	Messages *any `json:"messages,omitempty"`
}

type BaseWebhookEventObject struct {
	Type string `json:"type"`
	Id string `json:"id"`
}

type BaseWebhookEventEnvironment struct {
	Name string `json:"name"`
	Id string `json:"id"`
}

type BaseWebhookEventAttempts struct {
	WebhookId *int `json:"webhook_id,omitempty"`
	ResponseStatusCode *int `json:"response_status_code,omitempty"`
	ResponseHeaders map[string]string `json:"response_headers,omitempty"`
	ResponseBody *string `json:"response_body,omitempty"`
	MaxAttempts *int `json:"max_attempts,omitempty"`
	Id *string `json:"id,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	Address *string `json:"address,omitempty"`
}

type BaseWebhookEvent struct {
	Type string `json:"type"`
	Id string `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Object BaseWebhookEventObject `json:"object"`
	Environment BaseWebhookEventEnvironment `json:"environment"`
	Attempts []BaseWebhookEventAttempts `json:"attempts"`
}

type WebhookAssetStatus string

const (
	WebhookAssetStatusPreparing WebhookAssetStatus = "preparing"
	WebhookAssetStatusReady WebhookAssetStatus = "ready"
	WebhookAssetStatusErrored WebhookAssetStatus = "errored"
)

type WebhookAssetMaxStoredResolution string

const (
	WebhookAssetMaxStoredResolutionAudioOnly WebhookAssetMaxStoredResolution = "Audio only"
	WebhookAssetMaxStoredResolutionSD WebhookAssetMaxStoredResolution = "SD"
	WebhookAssetMaxStoredResolutionHD WebhookAssetMaxStoredResolution = "HD"
	WebhookAssetMaxStoredResolutionFHD WebhookAssetMaxStoredResolution = "FHD"
	WebhookAssetMaxStoredResolutionUHD WebhookAssetMaxStoredResolution = "UHD"
)

type WebhookAssetResolutionTier string

const (
	WebhookAssetResolutionTierAudioOnly WebhookAssetResolutionTier = "audio-only"
	WebhookAssetResolutionTier_720p WebhookAssetResolutionTier = "720p"
	WebhookAssetResolutionTier_1080p WebhookAssetResolutionTier = "1080p"
	WebhookAssetResolutionTier_1440p WebhookAssetResolutionTier = "1440p"
	WebhookAssetResolutionTier_2160p WebhookAssetResolutionTier = "2160p"
)

type WebhookAssetMaxResolutionTier string

const (
	WebhookAssetMaxResolutionTier_1080p WebhookAssetMaxResolutionTier = "1080p"
	WebhookAssetMaxResolutionTier_1440p WebhookAssetMaxResolutionTier = "1440p"
	WebhookAssetMaxResolutionTier_2160p WebhookAssetMaxResolutionTier = "2160p"
)

type WebhookAssetEncodingTier string

const (
	WebhookAssetEncodingTierSmart WebhookAssetEncodingTier = "smart"
	WebhookAssetEncodingTierBaseline WebhookAssetEncodingTier = "baseline"
	WebhookAssetEncodingTierPremium WebhookAssetEncodingTier = "premium"
)

type WebhookAssetVideoQuality string

const (
	WebhookAssetVideoQualityBasic WebhookAssetVideoQuality = "basic"
	WebhookAssetVideoQualityPlus WebhookAssetVideoQuality = "plus"
	WebhookAssetVideoQualityPremium WebhookAssetVideoQuality = "premium"
)

type WebhookAssetPlaybackIdsPolicy string

const (
	WebhookAssetPlaybackIdsPolicyPublic WebhookAssetPlaybackIdsPolicy = "public"
	WebhookAssetPlaybackIdsPolicySigned WebhookAssetPlaybackIdsPolicy = "signed"
	WebhookAssetPlaybackIdsPolicyDrm WebhookAssetPlaybackIdsPolicy = "drm"
)

type WebhookAssetPlaybackIds struct {
	Id string `json:"id"`
	Policy WebhookAssetPlaybackIdsPolicy `json:"policy"`
	DrmConfigurationId *string `json:"drm_configuration_id,omitempty"`
}

type WebhookAssetTracksType string

const (
	WebhookAssetTracksTypeVideo WebhookAssetTracksType = "video"
	WebhookAssetTracksTypeAudio WebhookAssetTracksType = "audio"
	WebhookAssetTracksTypeText WebhookAssetTracksType = "text"
)

type WebhookAssetTracksTextType string

const (
	WebhookAssetTracksTextTypeSubtitles WebhookAssetTracksTextType = "subtitles"
)

type WebhookAssetTracksTextSource string

const (
	WebhookAssetTracksTextSourceUploaded WebhookAssetTracksTextSource = "uploaded"
	WebhookAssetTracksTextSourceEmbedded WebhookAssetTracksTextSource = "embedded"
	WebhookAssetTracksTextSourceGeneratedLive WebhookAssetTracksTextSource = "generated_live"
	WebhookAssetTracksTextSourceGeneratedLiveFinal WebhookAssetTracksTextSource = "generated_live_final"
	WebhookAssetTracksTextSourceGeneratedVod WebhookAssetTracksTextSource = "generated_vod"
)

type WebhookAssetTracksStatus string

const (
	WebhookAssetTracksStatusPreparing WebhookAssetTracksStatus = "preparing"
	WebhookAssetTracksStatusReady WebhookAssetTracksStatus = "ready"
	WebhookAssetTracksStatusErrored WebhookAssetTracksStatus = "errored"
	WebhookAssetTracksStatusDeleted WebhookAssetTracksStatus = "deleted"
)

type WebhookAssetTracksError struct {
	Type *string `json:"type,omitempty"`
	Messages []string `json:"messages,omitempty"`
}

type WebhookAssetTracks struct {
	Id *string `json:"id,omitempty"`
	Type *WebhookAssetTracksType `json:"type,omitempty"`
	Duration *float64 `json:"duration,omitempty"`
	MaxWidth *int64 `json:"max_width,omitempty"`
	MaxHeight *int64 `json:"max_height,omitempty"`
	MaxFrameRate *float64 `json:"max_frame_rate,omitempty"`
	MaxChannels *int64 `json:"max_channels,omitempty"`
	TextType *WebhookAssetTracksTextType `json:"text_type,omitempty"`
	TextSource *WebhookAssetTracksTextSource `json:"text_source,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	Name *string `json:"name,omitempty"`
	ClosedCaptions *bool `json:"closed_captions,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Status *WebhookAssetTracksStatus `json:"status,omitempty"`
	Primary *bool `json:"primary,omitempty"`
	AutoLanguageConfidence *float64 `json:"auto_language_confidence,omitempty"`
	Error *WebhookAssetTracksError `json:"error,omitempty"`
}

type WebhookAssetErrors struct {
	Type *string `json:"type,omitempty"`
	Messages []string `json:"messages,omitempty"`
}

type WebhookAssetMasterStatus string

const (
	WebhookAssetMasterStatusReady WebhookAssetMasterStatus = "ready"
	WebhookAssetMasterStatusPreparing WebhookAssetMasterStatus = "preparing"
	WebhookAssetMasterStatusErrored WebhookAssetMasterStatus = "errored"
)

type WebhookAssetMaster struct {
	Status *WebhookAssetMasterStatus `json:"status,omitempty"`
	Url *string `json:"url,omitempty"`
}

type WebhookAssetMasterAccess string

const (
	WebhookAssetMasterAccessTemporary WebhookAssetMasterAccess = "temporary"
	WebhookAssetMasterAccessNone WebhookAssetMasterAccess = "none"
)

type WebhookAssetMp4Support string

const (
	WebhookAssetMp4SupportStandard WebhookAssetMp4Support = "standard"
	WebhookAssetMp4SupportNone WebhookAssetMp4Support = "none"
	WebhookAssetMp4SupportCapped1080p WebhookAssetMp4Support = "capped-1080p"
	WebhookAssetMp4SupportAudioOnly WebhookAssetMp4Support = "audio-only"
	WebhookAssetMp4SupportAudioOnlyCapped1080p WebhookAssetMp4Support = "audio-only,capped-1080p"
)

type WebhookAssetStaticRenditionsStatus string

const (
	WebhookAssetStaticRenditionsStatusReady WebhookAssetStaticRenditionsStatus = "ready"
	WebhookAssetStaticRenditionsStatusPreparing WebhookAssetStaticRenditionsStatus = "preparing"
	WebhookAssetStaticRenditionsStatusDisabled WebhookAssetStaticRenditionsStatus = "disabled"
	WebhookAssetStaticRenditionsStatusErrored WebhookAssetStaticRenditionsStatus = "errored"
)

type WebhookAssetStaticRenditionsFilesName string

const (
	WebhookAssetStaticRenditionsFilesNameLowMp4 WebhookAssetStaticRenditionsFilesName = "low.mp4"
	WebhookAssetStaticRenditionsFilesNameMediumMp4 WebhookAssetStaticRenditionsFilesName = "medium.mp4"
	WebhookAssetStaticRenditionsFilesNameHighMp4 WebhookAssetStaticRenditionsFilesName = "high.mp4"
	WebhookAssetStaticRenditionsFilesNameHighestMp4 WebhookAssetStaticRenditionsFilesName = "highest.mp4"
	WebhookAssetStaticRenditionsFilesNameAudioM4a WebhookAssetStaticRenditionsFilesName = "audio.m4a"
	WebhookAssetStaticRenditionsFilesNameCapped1080pMp4 WebhookAssetStaticRenditionsFilesName = "capped-1080p.mp4"
	WebhookAssetStaticRenditionsFilesName_2160pMp4 WebhookAssetStaticRenditionsFilesName = "2160p.mp4"
	WebhookAssetStaticRenditionsFilesName_1440pMp4 WebhookAssetStaticRenditionsFilesName = "1440p.mp4"
	WebhookAssetStaticRenditionsFilesName_1080pMp4 WebhookAssetStaticRenditionsFilesName = "1080p.mp4"
	WebhookAssetStaticRenditionsFilesName_720pMp4 WebhookAssetStaticRenditionsFilesName = "720p.mp4"
	WebhookAssetStaticRenditionsFilesName_540pMp4 WebhookAssetStaticRenditionsFilesName = "540p.mp4"
	WebhookAssetStaticRenditionsFilesName_480pMp4 WebhookAssetStaticRenditionsFilesName = "480p.mp4"
	WebhookAssetStaticRenditionsFilesName_360pMp4 WebhookAssetStaticRenditionsFilesName = "360p.mp4"
	WebhookAssetStaticRenditionsFilesName_270pMp4 WebhookAssetStaticRenditionsFilesName = "270p.mp4"
)

type WebhookAssetStaticRenditionsFilesExt string

const (
	WebhookAssetStaticRenditionsFilesExtMp4 WebhookAssetStaticRenditionsFilesExt = "mp4"
	WebhookAssetStaticRenditionsFilesExtM4a WebhookAssetStaticRenditionsFilesExt = "m4a"
)

type WebhookAssetStaticRenditionsFilesType string

const (
	WebhookAssetStaticRenditionsFilesTypeStandard WebhookAssetStaticRenditionsFilesType = "standard"
	WebhookAssetStaticRenditionsFilesTypeAdvanced WebhookAssetStaticRenditionsFilesType = "advanced"
)

type WebhookAssetStaticRenditionsFilesStatus string

const (
	WebhookAssetStaticRenditionsFilesStatusReady WebhookAssetStaticRenditionsFilesStatus = "ready"
	WebhookAssetStaticRenditionsFilesStatusPreparing WebhookAssetStaticRenditionsFilesStatus = "preparing"
	WebhookAssetStaticRenditionsFilesStatusSkipped WebhookAssetStaticRenditionsFilesStatus = "skipped"
	WebhookAssetStaticRenditionsFilesStatusErrored WebhookAssetStaticRenditionsFilesStatus = "errored"
)

type WebhookAssetStaticRenditionsFilesResolutionTier string

const (
	WebhookAssetStaticRenditionsFilesResolutionTier_2160p WebhookAssetStaticRenditionsFilesResolutionTier = "2160p"
	WebhookAssetStaticRenditionsFilesResolutionTier_1440p WebhookAssetStaticRenditionsFilesResolutionTier = "1440p"
	WebhookAssetStaticRenditionsFilesResolutionTier_1080p WebhookAssetStaticRenditionsFilesResolutionTier = "1080p"
	WebhookAssetStaticRenditionsFilesResolutionTier_720p WebhookAssetStaticRenditionsFilesResolutionTier = "720p"
	WebhookAssetStaticRenditionsFilesResolutionTierAudioOnly WebhookAssetStaticRenditionsFilesResolutionTier = "audio-only"
)

type WebhookAssetStaticRenditionsFilesResolution string

const (
	WebhookAssetStaticRenditionsFilesResolutionHighest WebhookAssetStaticRenditionsFilesResolution = "highest"
	WebhookAssetStaticRenditionsFilesResolutionAudioOnly WebhookAssetStaticRenditionsFilesResolution = "audio-only"
	WebhookAssetStaticRenditionsFilesResolution_2160p WebhookAssetStaticRenditionsFilesResolution = "2160p"
	WebhookAssetStaticRenditionsFilesResolution_1440p WebhookAssetStaticRenditionsFilesResolution = "1440p"
	WebhookAssetStaticRenditionsFilesResolution_1080p WebhookAssetStaticRenditionsFilesResolution = "1080p"
	WebhookAssetStaticRenditionsFilesResolution_720p WebhookAssetStaticRenditionsFilesResolution = "720p"
	WebhookAssetStaticRenditionsFilesResolution_540p WebhookAssetStaticRenditionsFilesResolution = "540p"
	WebhookAssetStaticRenditionsFilesResolution_480p WebhookAssetStaticRenditionsFilesResolution = "480p"
	WebhookAssetStaticRenditionsFilesResolution_360p WebhookAssetStaticRenditionsFilesResolution = "360p"
	WebhookAssetStaticRenditionsFilesResolution_270p WebhookAssetStaticRenditionsFilesResolution = "270p"
)

type WebhookAssetStaticRenditionsFiles struct {
	Name *WebhookAssetStaticRenditionsFilesName `json:"name,omitempty"`
	Ext *WebhookAssetStaticRenditionsFilesExt `json:"ext,omitempty"`
	Height *int32 `json:"height,omitempty"`
	Width *int32 `json:"width,omitempty"`
	Bitrate *int64 `json:"bitrate,omitempty"`
	Filesize *int64 `json:"filesize,omitempty"`
	Type *WebhookAssetStaticRenditionsFilesType `json:"type,omitempty"`
	Status *WebhookAssetStaticRenditionsFilesStatus `json:"status,omitempty"`
	ResolutionTier *WebhookAssetStaticRenditionsFilesResolutionTier `json:"resolution_tier,omitempty"`
	Resolution *WebhookAssetStaticRenditionsFilesResolution `json:"resolution,omitempty"`
	Id *string `json:"id,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type WebhookAssetStaticRenditions struct {
	Status *WebhookAssetStaticRenditionsStatus `json:"status,omitempty"`
	Files []WebhookAssetStaticRenditionsFiles `json:"files,omitempty"`
}

type WebhookAssetRecordingTimesStartedAt struct {
	Nanos *int32 `json:"nanos,omitempty"`
	Seconds int32 `json:"seconds"`
}

type WebhookAssetRecordingTimesType string

const (
	WebhookAssetRecordingTimesTypeContent WebhookAssetRecordingTimesType = "content"
	WebhookAssetRecordingTimesTypeSlate WebhookAssetRecordingTimesType = "slate"
)

type WebhookAssetRecordingTimes struct {
	StartedAt *WebhookAssetRecordingTimesStartedAt `json:"started_at,omitempty"`
	Duration *float64 `json:"duration,omitempty"`
	Type *WebhookAssetRecordingTimesType `json:"type,omitempty"`
}

type WebhookAssetNonStandardInputReasonsVideoGopSize string

const (
	WebhookAssetNonStandardInputReasonsVideoGopSizeHigh WebhookAssetNonStandardInputReasonsVideoGopSize = "high"
)

type WebhookAssetNonStandardInputReasonsVideoBitrate string

const (
	WebhookAssetNonStandardInputReasonsVideoBitrateHigh WebhookAssetNonStandardInputReasonsVideoBitrate = "high"
)

type WebhookAssetNonStandardInputReasonsVideoEditList string

const (
	WebhookAssetNonStandardInputReasonsVideoEditListNonStandard WebhookAssetNonStandardInputReasonsVideoEditList = "non-standard"
)

type WebhookAssetNonStandardInputReasonsAudioEditList string

const (
	WebhookAssetNonStandardInputReasonsAudioEditListNonStandard WebhookAssetNonStandardInputReasonsAudioEditList = "non-standard"
)

type WebhookAssetNonStandardInputReasonsUnexpectedMediaFileParameters string

const (
	WebhookAssetNonStandardInputReasonsUnexpectedMediaFileParametersNonStandard WebhookAssetNonStandardInputReasonsUnexpectedMediaFileParameters = "non-standard"
)

type WebhookAssetNonStandardInputReasons struct {
	VideoCodec *string `json:"video_codec,omitempty"`
	AudioCodec *string `json:"audio_codec,omitempty"`
	VideoGopSize *WebhookAssetNonStandardInputReasonsVideoGopSize `json:"video_gop_size,omitempty"`
	VideoFrameRate *string `json:"video_frame_rate,omitempty"`
	VideoResolution *string `json:"video_resolution,omitempty"`
	VideoBitrate *WebhookAssetNonStandardInputReasonsVideoBitrate `json:"video_bitrate,omitempty"`
	PixelAspectRatio *string `json:"pixel_aspect_ratio,omitempty"`
	VideoEditList *WebhookAssetNonStandardInputReasonsVideoEditList `json:"video_edit_list,omitempty"`
	AudioEditList *WebhookAssetNonStandardInputReasonsAudioEditList `json:"audio_edit_list,omitempty"`
	UnexpectedMediaFileParameters *WebhookAssetNonStandardInputReasonsUnexpectedMediaFileParameters `json:"unexpected_media_file_parameters,omitempty"`
	UnsupportedPixelFormat *string `json:"unsupported_pixel_format,omitempty"`
	UnexpectedVideoParameters *string `json:"unexpected_video_parameters,omitempty"`
}

type WebhookAssetIngestType string

const (
	WebhookAssetIngestTypeOnDemandUrl WebhookAssetIngestType = "on_demand_url"
	WebhookAssetIngestTypeOnDemandDirectUpload WebhookAssetIngestType = "on_demand_direct_upload"
	WebhookAssetIngestTypeOnDemandClip WebhookAssetIngestType = "on_demand_clip"
	WebhookAssetIngestTypeLiveRtmp WebhookAssetIngestType = "live_rtmp"
	WebhookAssetIngestTypeLiveSrt WebhookAssetIngestType = "live_srt"
)

type WebhookAssetMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookAssetProgressState string

const (
	WebhookAssetProgressStateIngesting WebhookAssetProgressState = "ingesting"
	WebhookAssetProgressStateTranscoding WebhookAssetProgressState = "transcoding"
	WebhookAssetProgressStateCompleted WebhookAssetProgressState = "completed"
	WebhookAssetProgressStateLive WebhookAssetProgressState = "live"
	WebhookAssetProgressStateErrored WebhookAssetProgressState = "errored"
)

type WebhookAssetProgress struct {
	State WebhookAssetProgressState `json:"state"`
	Progress float64 `json:"progress"`
}

type WebhookAssetDirectives struct {
	Id string `json:"id"`
}

type WebhookAssetShotsStatus string

const (
	WebhookAssetShotsStatusPending WebhookAssetShotsStatus = "pending"
	WebhookAssetShotsStatusCompleted WebhookAssetShotsStatus = "completed"
	WebhookAssetShotsStatusErrored WebhookAssetShotsStatus = "errored"
	WebhookAssetShotsStatusSkipped WebhookAssetShotsStatus = "skipped"
	WebhookAssetShotsStatusDeleted WebhookAssetShotsStatus = "deleted"
)

type WebhookAssetShotsErrors struct {
	Type *string `json:"type,omitempty"`
	Messages []string `json:"messages,omitempty"`
}

type WebhookAssetShots struct {
	Status WebhookAssetShotsStatus `json:"status"`
	ShotsManifestUrl *string `json:"shots_manifest_url,omitempty"`
	Errors *WebhookAssetShotsErrors `json:"errors,omitempty"`
}

type WebhookAsset struct {
	Id string `json:"id"`
	CreatedAt int32 `json:"created_at"`
	Status WebhookAssetStatus `json:"status"`
	Duration *float64 `json:"duration,omitempty"`
	MaxStoredResolution *WebhookAssetMaxStoredResolution `json:"max_stored_resolution,omitempty"`
	ResolutionTier *WebhookAssetResolutionTier `json:"resolution_tier,omitempty"`
	MaxResolutionTier WebhookAssetMaxResolutionTier `json:"max_resolution_tier"`
	EncodingTier WebhookAssetEncodingTier `json:"encoding_tier"`
	VideoQuality *WebhookAssetVideoQuality `json:"video_quality,omitempty"`
	MaxStoredFrameRate *float64 `json:"max_stored_frame_rate,omitempty"`
	AspectRatio *string `json:"aspect_ratio,omitempty"`
	PlaybackIds []WebhookAssetPlaybackIds `json:"playback_ids,omitempty"`
	Tracks []WebhookAssetTracks `json:"tracks,omitempty"`
	Errors *WebhookAssetErrors `json:"errors,omitempty"`
	UploadId *string `json:"upload_id,omitempty"`
	IsLive *bool `json:"is_live,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	LiveStreamId *string `json:"live_stream_id,omitempty"`
	Master *WebhookAssetMaster `json:"master,omitempty"`
	MasterAccess WebhookAssetMasterAccess `json:"master_access"`
	Mp4Support *WebhookAssetMp4Support `json:"mp4_support,omitempty"`
	SourceAssetId *string `json:"source_asset_id,omitempty"`
	NormalizeAudio *bool `json:"normalize_audio,omitempty"`
	StaticRenditions *WebhookAssetStaticRenditions `json:"static_renditions,omitempty"`
	RecordingTimes []WebhookAssetRecordingTimes `json:"recording_times,omitempty"`
	NonStandardInputReasons *WebhookAssetNonStandardInputReasons `json:"non_standard_input_reasons,omitempty"`
	Test *bool `json:"test,omitempty"`
	IngestType *WebhookAssetIngestType `json:"ingest_type,omitempty"`
	Meta *WebhookAssetMeta `json:"meta,omitempty"`
	Progress WebhookAssetProgress `json:"progress"`
	Directives []WebhookAssetDirectives `json:"directives,omitempty"`
	GenerateShots *bool `json:"generate_shots,omitempty"`
	Shots *WebhookAssetShots `json:"shots,omitempty"`
}

type WebhookAssetTrackType string

const (
	WebhookAssetTrackTypeVideo WebhookAssetTrackType = "video"
	WebhookAssetTrackTypeAudio WebhookAssetTrackType = "audio"
	WebhookAssetTrackTypeText WebhookAssetTrackType = "text"
)

type WebhookAssetTrackTextType string

const (
	WebhookAssetTrackTextTypeSubtitles WebhookAssetTrackTextType = "subtitles"
)

type WebhookAssetTrackTextSource string

const (
	WebhookAssetTrackTextSourceUploaded WebhookAssetTrackTextSource = "uploaded"
	WebhookAssetTrackTextSourceEmbedded WebhookAssetTrackTextSource = "embedded"
	WebhookAssetTrackTextSourceGeneratedLive WebhookAssetTrackTextSource = "generated_live"
	WebhookAssetTrackTextSourceGeneratedLiveFinal WebhookAssetTrackTextSource = "generated_live_final"
	WebhookAssetTrackTextSourceGeneratedVod WebhookAssetTrackTextSource = "generated_vod"
)

type WebhookAssetTrackStatus string

const (
	WebhookAssetTrackStatusPreparing WebhookAssetTrackStatus = "preparing"
	WebhookAssetTrackStatusReady WebhookAssetTrackStatus = "ready"
	WebhookAssetTrackStatusErrored WebhookAssetTrackStatus = "errored"
	WebhookAssetTrackStatusDeleted WebhookAssetTrackStatus = "deleted"
)

type WebhookAssetTrackError struct {
	Type *string `json:"type,omitempty"`
	Messages []string `json:"messages,omitempty"`
}

type WebhookAssetTrack struct {
	Id *string `json:"id,omitempty"`
	Type *WebhookAssetTrackType `json:"type,omitempty"`
	Duration *float64 `json:"duration,omitempty"`
	MaxWidth *int64 `json:"max_width,omitempty"`
	MaxHeight *int64 `json:"max_height,omitempty"`
	MaxFrameRate *float64 `json:"max_frame_rate,omitempty"`
	MaxChannels *int64 `json:"max_channels,omitempty"`
	TextType *WebhookAssetTrackTextType `json:"text_type,omitempty"`
	TextSource *WebhookAssetTrackTextSource `json:"text_source,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	Name *string `json:"name,omitempty"`
	ClosedCaptions *bool `json:"closed_captions,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Status *WebhookAssetTrackStatus `json:"status,omitempty"`
	Primary *bool `json:"primary,omitempty"`
	AutoLanguageConfidence *float64 `json:"auto_language_confidence,omitempty"`
	AssetId *string `json:"asset_id,omitempty"`
	Error *WebhookAssetTrackError `json:"error,omitempty"`
}

type WebhookAssetShotsStatus string

const (
	WebhookAssetShotsStatusPending WebhookAssetShotsStatus = "pending"
	WebhookAssetShotsStatusCompleted WebhookAssetShotsStatus = "completed"
	WebhookAssetShotsStatusErrored WebhookAssetShotsStatus = "errored"
	WebhookAssetShotsStatusSkipped WebhookAssetShotsStatus = "skipped"
	WebhookAssetShotsStatusDeleted WebhookAssetShotsStatus = "deleted"
)

type WebhookAssetShotsErrors struct {
	Type *string `json:"type,omitempty"`
	Messages []string `json:"messages,omitempty"`
}

type WebhookAssetShots struct {
	Status WebhookAssetShotsStatus `json:"status"`
	ShotsManifestUrl *string `json:"shots_manifest_url,omitempty"`
	Errors *WebhookAssetShotsErrors `json:"errors,omitempty"`
}

type WebhookAssetStaticRenditionName string

const (
	WebhookAssetStaticRenditionNameLowMp4 WebhookAssetStaticRenditionName = "low.mp4"
	WebhookAssetStaticRenditionNameMediumMp4 WebhookAssetStaticRenditionName = "medium.mp4"
	WebhookAssetStaticRenditionNameHighMp4 WebhookAssetStaticRenditionName = "high.mp4"
	WebhookAssetStaticRenditionNameHighestMp4 WebhookAssetStaticRenditionName = "highest.mp4"
	WebhookAssetStaticRenditionNameAudioM4a WebhookAssetStaticRenditionName = "audio.m4a"
	WebhookAssetStaticRenditionNameCapped1080pMp4 WebhookAssetStaticRenditionName = "capped-1080p.mp4"
	WebhookAssetStaticRenditionName_2160pMp4 WebhookAssetStaticRenditionName = "2160p.mp4"
	WebhookAssetStaticRenditionName_1440pMp4 WebhookAssetStaticRenditionName = "1440p.mp4"
	WebhookAssetStaticRenditionName_1080pMp4 WebhookAssetStaticRenditionName = "1080p.mp4"
	WebhookAssetStaticRenditionName_720pMp4 WebhookAssetStaticRenditionName = "720p.mp4"
	WebhookAssetStaticRenditionName_540pMp4 WebhookAssetStaticRenditionName = "540p.mp4"
	WebhookAssetStaticRenditionName_480pMp4 WebhookAssetStaticRenditionName = "480p.mp4"
	WebhookAssetStaticRenditionName_360pMp4 WebhookAssetStaticRenditionName = "360p.mp4"
	WebhookAssetStaticRenditionName_270pMp4 WebhookAssetStaticRenditionName = "270p.mp4"
)

type WebhookAssetStaticRenditionExt string

const (
	WebhookAssetStaticRenditionExtMp4 WebhookAssetStaticRenditionExt = "mp4"
	WebhookAssetStaticRenditionExtM4a WebhookAssetStaticRenditionExt = "m4a"
)

type WebhookAssetStaticRenditionType string

const (
	WebhookAssetStaticRenditionTypeStandard WebhookAssetStaticRenditionType = "standard"
	WebhookAssetStaticRenditionTypeAdvanced WebhookAssetStaticRenditionType = "advanced"
)

type WebhookAssetStaticRenditionStatus string

const (
	WebhookAssetStaticRenditionStatusReady WebhookAssetStaticRenditionStatus = "ready"
	WebhookAssetStaticRenditionStatusPreparing WebhookAssetStaticRenditionStatus = "preparing"
	WebhookAssetStaticRenditionStatusSkipped WebhookAssetStaticRenditionStatus = "skipped"
	WebhookAssetStaticRenditionStatusErrored WebhookAssetStaticRenditionStatus = "errored"
)

type WebhookAssetStaticRenditionResolutionTier string

const (
	WebhookAssetStaticRenditionResolutionTier_2160p WebhookAssetStaticRenditionResolutionTier = "2160p"
	WebhookAssetStaticRenditionResolutionTier_1440p WebhookAssetStaticRenditionResolutionTier = "1440p"
	WebhookAssetStaticRenditionResolutionTier_1080p WebhookAssetStaticRenditionResolutionTier = "1080p"
	WebhookAssetStaticRenditionResolutionTier_720p WebhookAssetStaticRenditionResolutionTier = "720p"
	WebhookAssetStaticRenditionResolutionTierAudioOnly WebhookAssetStaticRenditionResolutionTier = "audio-only"
)

type WebhookAssetStaticRenditionResolution string

const (
	WebhookAssetStaticRenditionResolutionHighest WebhookAssetStaticRenditionResolution = "highest"
	WebhookAssetStaticRenditionResolutionAudioOnly WebhookAssetStaticRenditionResolution = "audio-only"
	WebhookAssetStaticRenditionResolution_2160p WebhookAssetStaticRenditionResolution = "2160p"
	WebhookAssetStaticRenditionResolution_1440p WebhookAssetStaticRenditionResolution = "1440p"
	WebhookAssetStaticRenditionResolution_1080p WebhookAssetStaticRenditionResolution = "1080p"
	WebhookAssetStaticRenditionResolution_720p WebhookAssetStaticRenditionResolution = "720p"
	WebhookAssetStaticRenditionResolution_540p WebhookAssetStaticRenditionResolution = "540p"
	WebhookAssetStaticRenditionResolution_480p WebhookAssetStaticRenditionResolution = "480p"
	WebhookAssetStaticRenditionResolution_360p WebhookAssetStaticRenditionResolution = "360p"
	WebhookAssetStaticRenditionResolution_270p WebhookAssetStaticRenditionResolution = "270p"
)

type WebhookAssetStaticRenditionError struct {
	Type *string `json:"type,omitempty"`
	Messages []string `json:"messages,omitempty"`
}

type WebhookAssetStaticRendition struct {
	Name *WebhookAssetStaticRenditionName `json:"name,omitempty"`
	Ext *WebhookAssetStaticRenditionExt `json:"ext,omitempty"`
	Height *int32 `json:"height,omitempty"`
	Width *int32 `json:"width,omitempty"`
	Bitrate *int64 `json:"bitrate,omitempty"`
	Filesize *string `json:"filesize,omitempty"`
	Type *WebhookAssetStaticRenditionType `json:"type,omitempty"`
	Status *WebhookAssetStaticRenditionStatus `json:"status,omitempty"`
	ResolutionTier *WebhookAssetStaticRenditionResolutionTier `json:"resolution_tier,omitempty"`
	Resolution *WebhookAssetStaticRenditionResolution `json:"resolution,omitempty"`
	Id *string `json:"id,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	AssetId *string `json:"asset_id,omitempty"`
	Error *WebhookAssetStaticRenditionError `json:"error,omitempty"`
}

type WebhookAssetWarningStatus string

const (
	WebhookAssetWarningStatusPreparing WebhookAssetWarningStatus = "preparing"
	WebhookAssetWarningStatusReady WebhookAssetWarningStatus = "ready"
	WebhookAssetWarningStatusErrored WebhookAssetWarningStatus = "errored"
)

type WebhookAssetWarningWarning struct {
	Type *string `json:"type,omitempty"`
	Message *string `json:"message,omitempty"`
}

type WebhookAssetWarning struct {
	Id *string `json:"id,omitempty"`
	LiveStreamId *string `json:"live_stream_id,omitempty"`
	SourceAssetId *string `json:"source_asset_id,omitempty"`
	UploadId *string `json:"upload_id,omitempty"`
	Status *WebhookAssetWarningStatus `json:"status,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Warning *WebhookAssetWarningWarning `json:"warning,omitempty"`
}

type WebhookDirectUploadStatus string

const (
	WebhookDirectUploadStatusWaiting WebhookDirectUploadStatus = "waiting"
	WebhookDirectUploadStatusAssetCreated WebhookDirectUploadStatus = "asset_created"
	WebhookDirectUploadStatusErrored WebhookDirectUploadStatus = "errored"
	WebhookDirectUploadStatusCancelled WebhookDirectUploadStatus = "cancelled"
	WebhookDirectUploadStatusTimedOut WebhookDirectUploadStatus = "timed_out"
)

type WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsVerticalAlign string

const (
	WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsVerticalAlignTop WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsVerticalAlign = "top"
	WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsVerticalAlignMiddle WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsVerticalAlign = "middle"
	WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsVerticalAlignBottom WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsVerticalAlign = "bottom"
)

type WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsHorizontalAlign string

const (
	WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsHorizontalAlignLeft WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsHorizontalAlign = "left"
	WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsHorizontalAlignCenter WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsHorizontalAlign = "center"
	WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsHorizontalAlignRight WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsHorizontalAlign = "right"
)

type WebhookDirectUploadNewAssetSettingsInputsOverlaySettings struct {
	VerticalAlign *WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsVerticalAlign `json:"vertical_align,omitempty"`
	VerticalMargin *string `json:"vertical_margin,omitempty"`
	HorizontalAlign *WebhookDirectUploadNewAssetSettingsInputsOverlaySettingsHorizontalAlign `json:"horizontal_align,omitempty"`
	HorizontalMargin *string `json:"horizontal_margin,omitempty"`
	Width *string `json:"width,omitempty"`
	Height *string `json:"height,omitempty"`
	Opacity *string `json:"opacity,omitempty"`
}

type WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode string

const (
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeEn WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "en"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeEs WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "es"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeIt WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "it"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodePt WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "pt"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeDe WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "de"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeFr WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "fr"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodePl WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "pl"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeRu WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "ru"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeNl WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "nl"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeCa WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "ca"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeTr WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "tr"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeSv WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "sv"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeUk WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "uk"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeNo WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "no"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeFi WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "fi"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeSk WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "sk"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeEl WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "el"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeCs WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "cs"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeHr WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "hr"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeDa WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "da"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeRo WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "ro"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeBg WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "bg"
	WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeAuto WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "auto"
)

type WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitles struct {
	Name *string `json:"name,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	LanguageCode *WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitlesLanguageCode `json:"language_code,omitempty"`
}

type WebhookDirectUploadNewAssetSettingsInputsType string

const (
	WebhookDirectUploadNewAssetSettingsInputsTypeVideo WebhookDirectUploadNewAssetSettingsInputsType = "video"
	WebhookDirectUploadNewAssetSettingsInputsTypeAudio WebhookDirectUploadNewAssetSettingsInputsType = "audio"
	WebhookDirectUploadNewAssetSettingsInputsTypeText WebhookDirectUploadNewAssetSettingsInputsType = "text"
)

type WebhookDirectUploadNewAssetSettingsInputsTextType string

const (
	WebhookDirectUploadNewAssetSettingsInputsTextTypeSubtitles WebhookDirectUploadNewAssetSettingsInputsTextType = "subtitles"
)

type WebhookDirectUploadNewAssetSettingsInputs struct {
	Url *string `json:"url,omitempty"`
	OverlaySettings *WebhookDirectUploadNewAssetSettingsInputsOverlaySettings `json:"overlay_settings,omitempty"`
	GeneratedSubtitles []WebhookDirectUploadNewAssetSettingsInputsGeneratedSubtitles `json:"generated_subtitles,omitempty"`
	StartTime *float64 `json:"start_time,omitempty"`
	EndTime *float64 `json:"end_time,omitempty"`
	Type *WebhookDirectUploadNewAssetSettingsInputsType `json:"type,omitempty"`
	TextType *WebhookDirectUploadNewAssetSettingsInputsTextType `json:"text_type,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	Name *string `json:"name,omitempty"`
	ClosedCaptions *bool `json:"closed_captions,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type WebhookDirectUploadNewAssetSettingsPlaybackPolicies string

const (
	WebhookDirectUploadNewAssetSettingsPlaybackPoliciesPublic WebhookDirectUploadNewAssetSettingsPlaybackPolicies = "public"
	WebhookDirectUploadNewAssetSettingsPlaybackPoliciesSigned WebhookDirectUploadNewAssetSettingsPlaybackPolicies = "signed"
	WebhookDirectUploadNewAssetSettingsPlaybackPoliciesDrm WebhookDirectUploadNewAssetSettingsPlaybackPolicies = "drm"
)

type WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPoliciesPolicy string

const (
	WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPoliciesPolicyPublic WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPoliciesPolicy = "public"
	WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPoliciesPolicySigned WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPoliciesPolicy = "signed"
	WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPoliciesPolicyDrm WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPoliciesPolicy = "drm"
)

type WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPolicies struct {
	Policy *WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPoliciesPolicy `json:"policy,omitempty"`
	DrmConfigurationId *string `json:"drm_configuration_id,omitempty"`
}

type WebhookDirectUploadNewAssetSettingsMp4Support string

const (
	WebhookDirectUploadNewAssetSettingsMp4SupportNone WebhookDirectUploadNewAssetSettingsMp4Support = "none"
	WebhookDirectUploadNewAssetSettingsMp4SupportStandard WebhookDirectUploadNewAssetSettingsMp4Support = "standard"
	WebhookDirectUploadNewAssetSettingsMp4SupportCapped1080p WebhookDirectUploadNewAssetSettingsMp4Support = "capped-1080p"
	WebhookDirectUploadNewAssetSettingsMp4SupportAudioOnly WebhookDirectUploadNewAssetSettingsMp4Support = "audio-only"
	WebhookDirectUploadNewAssetSettingsMp4SupportAudioOnlyCapped1080p WebhookDirectUploadNewAssetSettingsMp4Support = "audio-only,capped-1080p"
)

type WebhookDirectUploadNewAssetSettingsMasterAccess string

const (
	WebhookDirectUploadNewAssetSettingsMasterAccessNone WebhookDirectUploadNewAssetSettingsMasterAccess = "none"
	WebhookDirectUploadNewAssetSettingsMasterAccessTemporary WebhookDirectUploadNewAssetSettingsMasterAccess = "temporary"
)

type WebhookDirectUploadNewAssetSettingsMaxResolutionTier string

const (
	WebhookDirectUploadNewAssetSettingsMaxResolutionTier_1080p WebhookDirectUploadNewAssetSettingsMaxResolutionTier = "1080p"
	WebhookDirectUploadNewAssetSettingsMaxResolutionTier_1440p WebhookDirectUploadNewAssetSettingsMaxResolutionTier = "1440p"
	WebhookDirectUploadNewAssetSettingsMaxResolutionTier_2160p WebhookDirectUploadNewAssetSettingsMaxResolutionTier = "2160p"
)

type WebhookDirectUploadNewAssetSettingsEncodingTier string

const (
	WebhookDirectUploadNewAssetSettingsEncodingTierSmart WebhookDirectUploadNewAssetSettingsEncodingTier = "smart"
	WebhookDirectUploadNewAssetSettingsEncodingTierBaseline WebhookDirectUploadNewAssetSettingsEncodingTier = "baseline"
	WebhookDirectUploadNewAssetSettingsEncodingTierPremium WebhookDirectUploadNewAssetSettingsEncodingTier = "premium"
)

type WebhookDirectUploadNewAssetSettingsVideoQuality string

const (
	WebhookDirectUploadNewAssetSettingsVideoQualityBasic WebhookDirectUploadNewAssetSettingsVideoQuality = "basic"
	WebhookDirectUploadNewAssetSettingsVideoQualityPlus WebhookDirectUploadNewAssetSettingsVideoQuality = "plus"
	WebhookDirectUploadNewAssetSettingsVideoQualityPremium WebhookDirectUploadNewAssetSettingsVideoQuality = "premium"
)

type WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution string

const (
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolutionHighest WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "highest"
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolutionAudioOnly WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "audio-only"
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution_2160p WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "2160p"
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution_1440p WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "1440p"
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution_1080p WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "1080p"
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution_720p WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "720p"
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution_540p WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "540p"
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution_480p WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "480p"
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution_360p WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "360p"
	WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution_270p WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution = "270p"
)

type WebhookDirectUploadNewAssetSettingsStaticRenditions struct {
	Resolution WebhookDirectUploadNewAssetSettingsStaticRenditionsResolution `json:"resolution"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type WebhookDirectUploadNewAssetSettingsMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookDirectUploadNewAssetSettingsDirectives struct {
	Id string `json:"id"`
}

type WebhookDirectUploadNewAssetSettings struct {
	Inputs []WebhookDirectUploadNewAssetSettingsInputs `json:"inputs,omitempty"`
	PlaybackPolicies []WebhookDirectUploadNewAssetSettingsPlaybackPolicies `json:"playback_policies,omitempty"`
	AdvancedPlaybackPolicies []WebhookDirectUploadNewAssetSettingsAdvancedPlaybackPolicies `json:"advanced_playback_policies,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Mp4Support *WebhookDirectUploadNewAssetSettingsMp4Support `json:"mp4_support,omitempty"`
	NormalizeAudio *bool `json:"normalize_audio,omitempty"`
	MasterAccess *WebhookDirectUploadNewAssetSettingsMasterAccess `json:"master_access,omitempty"`
	Test *bool `json:"test,omitempty"`
	MaxResolutionTier *WebhookDirectUploadNewAssetSettingsMaxResolutionTier `json:"max_resolution_tier,omitempty"`
	EncodingTier *WebhookDirectUploadNewAssetSettingsEncodingTier `json:"encoding_tier,omitempty"`
	VideoQuality *WebhookDirectUploadNewAssetSettingsVideoQuality `json:"video_quality,omitempty"`
	StaticRenditions []WebhookDirectUploadNewAssetSettingsStaticRenditions `json:"static_renditions,omitempty"`
	Meta *WebhookDirectUploadNewAssetSettingsMeta `json:"meta,omitempty"`
	CopyOverlays *bool `json:"copy_overlays,omitempty"`
	Directives []WebhookDirectUploadNewAssetSettingsDirectives `json:"directives,omitempty"`
	GenerateShots *bool `json:"generate_shots,omitempty"`
}

type WebhookDirectUpload struct {
	Id string `json:"id"`
	Timeout int32 `json:"timeout"`
	Status WebhookDirectUploadStatus `json:"status"`
	NewAssetSettings *WebhookDirectUploadNewAssetSettings `json:"new_asset_settings,omitempty"`
	AssetId *string `json:"asset_id,omitempty"`
	CorsOrigin string `json:"cors_origin"`
	Url *string `json:"url,omitempty"`
	Test *bool `json:"test,omitempty"`
}

type WebhookLiveStreamStatus string

const (
	WebhookLiveStreamStatusActive WebhookLiveStreamStatus = "active"
	WebhookLiveStreamStatusIdle WebhookLiveStreamStatus = "idle"
	WebhookLiveStreamStatusDisabled WebhookLiveStreamStatus = "disabled"
)

type WebhookLiveStreamPlaybackIdsPolicy string

const (
	WebhookLiveStreamPlaybackIdsPolicyPublic WebhookLiveStreamPlaybackIdsPolicy = "public"
	WebhookLiveStreamPlaybackIdsPolicySigned WebhookLiveStreamPlaybackIdsPolicy = "signed"
	WebhookLiveStreamPlaybackIdsPolicyDrm WebhookLiveStreamPlaybackIdsPolicy = "drm"
)

type WebhookLiveStreamPlaybackIds struct {
	Id string `json:"id"`
	Policy WebhookLiveStreamPlaybackIdsPolicy `json:"policy"`
	DrmConfigurationId *string `json:"drm_configuration_id,omitempty"`
}

type WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsVerticalAlign string

const (
	WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsVerticalAlignTop WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsVerticalAlign = "top"
	WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsVerticalAlignMiddle WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsVerticalAlign = "middle"
	WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsVerticalAlignBottom WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsVerticalAlign = "bottom"
)

type WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsHorizontalAlign string

const (
	WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsHorizontalAlignLeft WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsHorizontalAlign = "left"
	WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsHorizontalAlignCenter WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsHorizontalAlign = "center"
	WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsHorizontalAlignRight WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsHorizontalAlign = "right"
)

type WebhookLiveStreamNewAssetSettingsInputsOverlaySettings struct {
	VerticalAlign *WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsVerticalAlign `json:"vertical_align,omitempty"`
	VerticalMargin *string `json:"vertical_margin,omitempty"`
	HorizontalAlign *WebhookLiveStreamNewAssetSettingsInputsOverlaySettingsHorizontalAlign `json:"horizontal_align,omitempty"`
	HorizontalMargin *string `json:"horizontal_margin,omitempty"`
	Width *string `json:"width,omitempty"`
	Height *string `json:"height,omitempty"`
	Opacity *string `json:"opacity,omitempty"`
}

type WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode string

const (
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeEn WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "en"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeEs WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "es"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeIt WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "it"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodePt WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "pt"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeDe WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "de"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeFr WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "fr"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodePl WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "pl"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeRu WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "ru"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeNl WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "nl"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeCa WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "ca"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeTr WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "tr"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeSv WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "sv"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeUk WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "uk"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeNo WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "no"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeFi WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "fi"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeSk WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "sk"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeEl WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "el"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeCs WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "cs"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeHr WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "hr"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeDa WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "da"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeRo WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "ro"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeBg WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "bg"
	WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCodeAuto WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode = "auto"
)

type WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitles struct {
	Name *string `json:"name,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	LanguageCode *WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitlesLanguageCode `json:"language_code,omitempty"`
}

type WebhookLiveStreamNewAssetSettingsInputsType string

const (
	WebhookLiveStreamNewAssetSettingsInputsTypeVideo WebhookLiveStreamNewAssetSettingsInputsType = "video"
	WebhookLiveStreamNewAssetSettingsInputsTypeAudio WebhookLiveStreamNewAssetSettingsInputsType = "audio"
	WebhookLiveStreamNewAssetSettingsInputsTypeText WebhookLiveStreamNewAssetSettingsInputsType = "text"
)

type WebhookLiveStreamNewAssetSettingsInputsTextType string

const (
	WebhookLiveStreamNewAssetSettingsInputsTextTypeSubtitles WebhookLiveStreamNewAssetSettingsInputsTextType = "subtitles"
)

type WebhookLiveStreamNewAssetSettingsInputs struct {
	Url *string `json:"url,omitempty"`
	OverlaySettings *WebhookLiveStreamNewAssetSettingsInputsOverlaySettings `json:"overlay_settings,omitempty"`
	GeneratedSubtitles []WebhookLiveStreamNewAssetSettingsInputsGeneratedSubtitles `json:"generated_subtitles,omitempty"`
	StartTime *float64 `json:"start_time,omitempty"`
	EndTime *float64 `json:"end_time,omitempty"`
	Type *WebhookLiveStreamNewAssetSettingsInputsType `json:"type,omitempty"`
	TextType *WebhookLiveStreamNewAssetSettingsInputsTextType `json:"text_type,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	Name *string `json:"name,omitempty"`
	ClosedCaptions *bool `json:"closed_captions,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type WebhookLiveStreamNewAssetSettingsPlaybackPolicies string

const (
	WebhookLiveStreamNewAssetSettingsPlaybackPoliciesPublic WebhookLiveStreamNewAssetSettingsPlaybackPolicies = "public"
	WebhookLiveStreamNewAssetSettingsPlaybackPoliciesSigned WebhookLiveStreamNewAssetSettingsPlaybackPolicies = "signed"
	WebhookLiveStreamNewAssetSettingsPlaybackPoliciesDrm WebhookLiveStreamNewAssetSettingsPlaybackPolicies = "drm"
)

type WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPoliciesPolicy string

const (
	WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPoliciesPolicyPublic WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPoliciesPolicy = "public"
	WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPoliciesPolicySigned WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPoliciesPolicy = "signed"
	WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPoliciesPolicyDrm WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPoliciesPolicy = "drm"
)

type WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPolicies struct {
	Policy *WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPoliciesPolicy `json:"policy,omitempty"`
	DrmConfigurationId *string `json:"drm_configuration_id,omitempty"`
}

type WebhookLiveStreamNewAssetSettingsMp4Support string

const (
	WebhookLiveStreamNewAssetSettingsMp4SupportNone WebhookLiveStreamNewAssetSettingsMp4Support = "none"
	WebhookLiveStreamNewAssetSettingsMp4SupportStandard WebhookLiveStreamNewAssetSettingsMp4Support = "standard"
	WebhookLiveStreamNewAssetSettingsMp4SupportCapped1080p WebhookLiveStreamNewAssetSettingsMp4Support = "capped-1080p"
	WebhookLiveStreamNewAssetSettingsMp4SupportAudioOnly WebhookLiveStreamNewAssetSettingsMp4Support = "audio-only"
	WebhookLiveStreamNewAssetSettingsMp4SupportAudioOnlyCapped1080p WebhookLiveStreamNewAssetSettingsMp4Support = "audio-only,capped-1080p"
)

type WebhookLiveStreamNewAssetSettingsMasterAccess string

const (
	WebhookLiveStreamNewAssetSettingsMasterAccessNone WebhookLiveStreamNewAssetSettingsMasterAccess = "none"
	WebhookLiveStreamNewAssetSettingsMasterAccessTemporary WebhookLiveStreamNewAssetSettingsMasterAccess = "temporary"
)

type WebhookLiveStreamNewAssetSettingsMaxResolutionTier string

const (
	WebhookLiveStreamNewAssetSettingsMaxResolutionTier_1080p WebhookLiveStreamNewAssetSettingsMaxResolutionTier = "1080p"
	WebhookLiveStreamNewAssetSettingsMaxResolutionTier_1440p WebhookLiveStreamNewAssetSettingsMaxResolutionTier = "1440p"
	WebhookLiveStreamNewAssetSettingsMaxResolutionTier_2160p WebhookLiveStreamNewAssetSettingsMaxResolutionTier = "2160p"
)

type WebhookLiveStreamNewAssetSettingsEncodingTier string

const (
	WebhookLiveStreamNewAssetSettingsEncodingTierSmart WebhookLiveStreamNewAssetSettingsEncodingTier = "smart"
	WebhookLiveStreamNewAssetSettingsEncodingTierBaseline WebhookLiveStreamNewAssetSettingsEncodingTier = "baseline"
	WebhookLiveStreamNewAssetSettingsEncodingTierPremium WebhookLiveStreamNewAssetSettingsEncodingTier = "premium"
)

type WebhookLiveStreamNewAssetSettingsVideoQuality string

const (
	WebhookLiveStreamNewAssetSettingsVideoQualityBasic WebhookLiveStreamNewAssetSettingsVideoQuality = "basic"
	WebhookLiveStreamNewAssetSettingsVideoQualityPlus WebhookLiveStreamNewAssetSettingsVideoQuality = "plus"
	WebhookLiveStreamNewAssetSettingsVideoQualityPremium WebhookLiveStreamNewAssetSettingsVideoQuality = "premium"
)

type WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution string

const (
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolutionHighest WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "highest"
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolutionAudioOnly WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "audio-only"
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution_2160p WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "2160p"
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution_1440p WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "1440p"
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution_1080p WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "1080p"
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution_720p WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "720p"
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution_540p WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "540p"
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution_480p WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "480p"
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution_360p WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "360p"
	WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution_270p WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution = "270p"
)

type WebhookLiveStreamNewAssetSettingsStaticRenditions struct {
	Resolution WebhookLiveStreamNewAssetSettingsStaticRenditionsResolution `json:"resolution"`
	Passthrough *string `json:"passthrough,omitempty"`
}

type WebhookLiveStreamNewAssetSettingsMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookLiveStreamNewAssetSettingsDirectives struct {
	Id string `json:"id"`
}

type WebhookLiveStreamNewAssetSettings struct {
	Inputs []WebhookLiveStreamNewAssetSettingsInputs `json:"inputs,omitempty"`
	PlaybackPolicies []WebhookLiveStreamNewAssetSettingsPlaybackPolicies `json:"playback_policies,omitempty"`
	AdvancedPlaybackPolicies []WebhookLiveStreamNewAssetSettingsAdvancedPlaybackPolicies `json:"advanced_playback_policies,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Mp4Support *WebhookLiveStreamNewAssetSettingsMp4Support `json:"mp4_support,omitempty"`
	NormalizeAudio *bool `json:"normalize_audio,omitempty"`
	MasterAccess *WebhookLiveStreamNewAssetSettingsMasterAccess `json:"master_access,omitempty"`
	Test *bool `json:"test,omitempty"`
	MaxResolutionTier *WebhookLiveStreamNewAssetSettingsMaxResolutionTier `json:"max_resolution_tier,omitempty"`
	EncodingTier *WebhookLiveStreamNewAssetSettingsEncodingTier `json:"encoding_tier,omitempty"`
	VideoQuality *WebhookLiveStreamNewAssetSettingsVideoQuality `json:"video_quality,omitempty"`
	StaticRenditions []WebhookLiveStreamNewAssetSettingsStaticRenditions `json:"static_renditions,omitempty"`
	Meta *WebhookLiveStreamNewAssetSettingsMeta `json:"meta,omitempty"`
	CopyOverlays *bool `json:"copy_overlays,omitempty"`
	Directives []WebhookLiveStreamNewAssetSettingsDirectives `json:"directives,omitempty"`
	GenerateShots *bool `json:"generate_shots,omitempty"`
}

type WebhookLiveStreamEmbeddedSubtitlesLanguageChannel string

const (
	WebhookLiveStreamEmbeddedSubtitlesLanguageChannelCc1 WebhookLiveStreamEmbeddedSubtitlesLanguageChannel = "cc1"
	WebhookLiveStreamEmbeddedSubtitlesLanguageChannelCc2 WebhookLiveStreamEmbeddedSubtitlesLanguageChannel = "cc2"
	WebhookLiveStreamEmbeddedSubtitlesLanguageChannelCc3 WebhookLiveStreamEmbeddedSubtitlesLanguageChannel = "cc3"
	WebhookLiveStreamEmbeddedSubtitlesLanguageChannelCc4 WebhookLiveStreamEmbeddedSubtitlesLanguageChannel = "cc4"
)

type WebhookLiveStreamEmbeddedSubtitles struct {
	Name string `json:"name"`
	Passthrough *string `json:"passthrough,omitempty"`
	LanguageCode string `json:"language_code"`
	LanguageChannel WebhookLiveStreamEmbeddedSubtitlesLanguageChannel `json:"language_channel"`
}

type WebhookLiveStreamGeneratedSubtitlesLanguageCode string

const (
	WebhookLiveStreamGeneratedSubtitlesLanguageCodeEn WebhookLiveStreamGeneratedSubtitlesLanguageCode = "en"
	WebhookLiveStreamGeneratedSubtitlesLanguageCodeEnUS WebhookLiveStreamGeneratedSubtitlesLanguageCode = "en-US"
	WebhookLiveStreamGeneratedSubtitlesLanguageCodeEs WebhookLiveStreamGeneratedSubtitlesLanguageCode = "es"
	WebhookLiveStreamGeneratedSubtitlesLanguageCodeFr WebhookLiveStreamGeneratedSubtitlesLanguageCode = "fr"
	WebhookLiveStreamGeneratedSubtitlesLanguageCodeDe WebhookLiveStreamGeneratedSubtitlesLanguageCode = "de"
	WebhookLiveStreamGeneratedSubtitlesLanguageCodePt WebhookLiveStreamGeneratedSubtitlesLanguageCode = "pt"
	WebhookLiveStreamGeneratedSubtitlesLanguageCodeIt WebhookLiveStreamGeneratedSubtitlesLanguageCode = "it"
)

type WebhookLiveStreamGeneratedSubtitles struct {
	Name string `json:"name"`
	Passthrough *string `json:"passthrough,omitempty"`
	LanguageCode WebhookLiveStreamGeneratedSubtitlesLanguageCode `json:"language_code"`
	TranscriptionVocabularyIds []string `json:"transcription_vocabulary_ids,omitempty"`
}

type WebhookLiveStreamSimulcastTargetsStatus string

const (
	WebhookLiveStreamSimulcastTargetsStatusIdle WebhookLiveStreamSimulcastTargetsStatus = "idle"
	WebhookLiveStreamSimulcastTargetsStatusStarting WebhookLiveStreamSimulcastTargetsStatus = "starting"
	WebhookLiveStreamSimulcastTargetsStatusBroadcasting WebhookLiveStreamSimulcastTargetsStatus = "broadcasting"
	WebhookLiveStreamSimulcastTargetsStatusErrored WebhookLiveStreamSimulcastTargetsStatus = "errored"
)

type WebhookLiveStreamSimulcastTargetsErrorSeverity string

const (
	WebhookLiveStreamSimulcastTargetsErrorSeverityNormal WebhookLiveStreamSimulcastTargetsErrorSeverity = "normal"
	WebhookLiveStreamSimulcastTargetsErrorSeverityFatal WebhookLiveStreamSimulcastTargetsErrorSeverity = "fatal"
)

type WebhookLiveStreamSimulcastTargets struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	Status WebhookLiveStreamSimulcastTargetsStatus `json:"status"`
	StreamKey *string `json:"stream_key,omitempty"`
	Url string `json:"url"`
	ErrorSeverity *WebhookLiveStreamSimulcastTargetsErrorSeverity `json:"error_severity,omitempty"`
}

type WebhookLiveStreamLatencyMode string

const (
	WebhookLiveStreamLatencyModeLow WebhookLiveStreamLatencyMode = "low"
	WebhookLiveStreamLatencyModeReduced WebhookLiveStreamLatencyMode = "reduced"
	WebhookLiveStreamLatencyModeStandard WebhookLiveStreamLatencyMode = "standard"
)

type WebhookLiveStreamActiveIngestProtocol string

const (
	WebhookLiveStreamActiveIngestProtocolRtmp WebhookLiveStreamActiveIngestProtocol = "rtmp"
	WebhookLiveStreamActiveIngestProtocolSrt WebhookLiveStreamActiveIngestProtocol = "srt"
)

type WebhookLiveStreamMeta struct {
	Title *string `json:"title,omitempty"`
}

type WebhookLiveStream struct {
	Id string `json:"id"`
	CreatedAt int32 `json:"created_at"`
	StreamKey string `json:"stream_key"`
	ActiveAssetId *string `json:"active_asset_id,omitempty"`
	RecentAssetIds []string `json:"recent_asset_ids,omitempty"`
	Status WebhookLiveStreamStatus `json:"status"`
	PlaybackIds []WebhookLiveStreamPlaybackIds `json:"playback_ids,omitempty"`
	NewAssetSettings *WebhookLiveStreamNewAssetSettings `json:"new_asset_settings,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	AudioOnly *bool `json:"audio_only,omitempty"`
	EmbeddedSubtitles []WebhookLiveStreamEmbeddedSubtitles `json:"embedded_subtitles,omitempty"`
	GeneratedSubtitles []WebhookLiveStreamGeneratedSubtitles `json:"generated_subtitles,omitempty"`
	ReconnectWindow *float32 `json:"reconnect_window,omitempty"`
	UseSlateForStandardLatency *bool `json:"use_slate_for_standard_latency,omitempty"`
	ReconnectSlateUrl *string `json:"reconnect_slate_url,omitempty"`
	ReducedLatency *bool `json:"reduced_latency,omitempty"`
	LowLatency *bool `json:"low_latency,omitempty"`
	SimulcastTargets []WebhookLiveStreamSimulcastTargets `json:"simulcast_targets,omitempty"`
	LatencyMode WebhookLiveStreamLatencyMode `json:"latency_mode"`
	Test *bool `json:"test,omitempty"`
	MaxContinuousDuration int32 `json:"max_continuous_duration"`
	SrtPassphrase *string `json:"srt_passphrase,omitempty"`
	ActiveIngestProtocol *WebhookLiveStreamActiveIngestProtocol `json:"active_ingest_protocol,omitempty"`
	Meta *WebhookLiveStreamMeta `json:"meta,omitempty"`
	Connected *bool `json:"connected,omitempty"`
	Recording *bool `json:"recording,omitempty"`
}

type WebhookLiveStreamWarningStatus string

const (
	WebhookLiveStreamWarningStatusActive WebhookLiveStreamWarningStatus = "active"
	WebhookLiveStreamWarningStatusIdle WebhookLiveStreamWarningStatus = "idle"
	WebhookLiveStreamWarningStatusDisabled WebhookLiveStreamWarningStatus = "disabled"
)

type WebhookLiveStreamWarningWarning struct {
	Type *string `json:"type,omitempty"`
	Message *string `json:"message,omitempty"`
}

type WebhookLiveStreamWarning struct {
	Id *string `json:"id,omitempty"`
	StreamKey *string `json:"stream_key,omitempty"`
	ActiveAssetId *string `json:"active_asset_id,omitempty"`
	Status *WebhookLiveStreamWarningStatus `json:"status,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Warning *WebhookLiveStreamWarningWarning `json:"warning,omitempty"`
}

type WebhookSimulcastTargetStatus string

const (
	WebhookSimulcastTargetStatusIdle WebhookSimulcastTargetStatus = "idle"
	WebhookSimulcastTargetStatusStarting WebhookSimulcastTargetStatus = "starting"
	WebhookSimulcastTargetStatusBroadcasting WebhookSimulcastTargetStatus = "broadcasting"
	WebhookSimulcastTargetStatusErrored WebhookSimulcastTargetStatus = "errored"
)

type WebhookSimulcastTargetErrorSeverity string

const (
	WebhookSimulcastTargetErrorSeverityNormal WebhookSimulcastTargetErrorSeverity = "normal"
	WebhookSimulcastTargetErrorSeverityFatal WebhookSimulcastTargetErrorSeverity = "fatal"
)

type WebhookSimulcastTarget struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	Status WebhookSimulcastTargetStatus `json:"status"`
	StreamKey *string `json:"stream_key,omitempty"`
	Url string `json:"url"`
	ErrorSeverity *WebhookSimulcastTargetErrorSeverity `json:"error_severity,omitempty"`
	LiveStreamId *string `json:"live_stream_id,omitempty"`
}

type WebhookVideoDeliveryHighTrafficDataAssetState string

const (
	WebhookVideoDeliveryHighTrafficDataAssetStateReady WebhookVideoDeliveryHighTrafficDataAssetState = "ready"
	WebhookVideoDeliveryHighTrafficDataAssetStateErrored WebhookVideoDeliveryHighTrafficDataAssetState = "errored"
	WebhookVideoDeliveryHighTrafficDataAssetStateDeleted WebhookVideoDeliveryHighTrafficDataAssetState = "deleted"
)

type WebhookVideoDeliveryHighTrafficDataAssetResolutionTier string

const (
	WebhookVideoDeliveryHighTrafficDataAssetResolutionTierAudioOnly WebhookVideoDeliveryHighTrafficDataAssetResolutionTier = "audio-only"
	WebhookVideoDeliveryHighTrafficDataAssetResolutionTier_720p WebhookVideoDeliveryHighTrafficDataAssetResolutionTier = "720p"
	WebhookVideoDeliveryHighTrafficDataAssetResolutionTier_1080p WebhookVideoDeliveryHighTrafficDataAssetResolutionTier = "1080p"
	WebhookVideoDeliveryHighTrafficDataAssetResolutionTier_1440p WebhookVideoDeliveryHighTrafficDataAssetResolutionTier = "1440p"
	WebhookVideoDeliveryHighTrafficDataAssetResolutionTier_2160p WebhookVideoDeliveryHighTrafficDataAssetResolutionTier = "2160p"
)

type WebhookVideoDeliveryHighTrafficDataAssetEncodingTier string

const (
	WebhookVideoDeliveryHighTrafficDataAssetEncodingTierSmart WebhookVideoDeliveryHighTrafficDataAssetEncodingTier = "smart"
	WebhookVideoDeliveryHighTrafficDataAssetEncodingTierBaseline WebhookVideoDeliveryHighTrafficDataAssetEncodingTier = "baseline"
	WebhookVideoDeliveryHighTrafficDataAssetEncodingTierPremium WebhookVideoDeliveryHighTrafficDataAssetEncodingTier = "premium"
)

type WebhookVideoDeliveryHighTrafficDataAssetVideoQuality string

const (
	WebhookVideoDeliveryHighTrafficDataAssetVideoQualityBasic WebhookVideoDeliveryHighTrafficDataAssetVideoQuality = "basic"
	WebhookVideoDeliveryHighTrafficDataAssetVideoQualityPlus WebhookVideoDeliveryHighTrafficDataAssetVideoQuality = "plus"
	WebhookVideoDeliveryHighTrafficDataAssetVideoQualityPremium WebhookVideoDeliveryHighTrafficDataAssetVideoQuality = "premium"
)

type WebhookVideoDeliveryHighTrafficDataDeliveredSecondsByResolution struct {
	Tier2160p *float64 `json:"tier_2160p,omitempty"`
	Tier1440p *float64 `json:"tier_1440p,omitempty"`
	Tier1080p *float64 `json:"tier_1080p,omitempty"`
	Tier720p *float64 `json:"tier_720p,omitempty"`
	TierAudioOnly *float64 `json:"tier_audio_only,omitempty"`
}

type WebhookVideoDeliveryHighTrafficData struct {
	LiveStreamId *string `json:"live_stream_id,omitempty"`
	AssetId string `json:"asset_id"`
	Passthrough *string `json:"passthrough,omitempty"`
	CreatedAt int32 `json:"created_at"`
	DeletedAt *int32 `json:"deleted_at,omitempty"`
	AssetState WebhookVideoDeliveryHighTrafficDataAssetState `json:"asset_state"`
	AssetDuration float64 `json:"asset_duration"`
	AssetResolutionTier WebhookVideoDeliveryHighTrafficDataAssetResolutionTier `json:"asset_resolution_tier"`
	AssetEncodingTier WebhookVideoDeliveryHighTrafficDataAssetEncodingTier `json:"asset_encoding_tier"`
	AssetVideoQuality *WebhookVideoDeliveryHighTrafficDataAssetVideoQuality `json:"asset_video_quality,omitempty"`
	DeliveredSeconds float64 `json:"delivered_seconds"`
	DeliveredSecondsByResolution WebhookVideoDeliveryHighTrafficDataDeliveredSecondsByResolution `json:"delivered_seconds_by_resolution"`
}

type WebhookVideoDeliveryHighTraffic struct {
	Data []WebhookVideoDeliveryHighTrafficData `json:"data,omitempty"`
	Timeframe []int64 `json:"timeframe,omitempty"`
	Threshold *int64 `json:"threshold,omitempty"`
	Id *string `json:"id,omitempty"`
}

type WebhookAskQuestionsJobDirective struct {
	Id string `json:"id"`
	RunId string `json:"run_id"`
}

type WebhookAskQuestionsJobWorkflow string

const (
	WebhookAskQuestionsJobWorkflowAskQuestions WebhookAskQuestionsJobWorkflow = "ask-questions"
)

type WebhookAskQuestionsJobParametersQuestions struct {
	Question string `json:"question"`
	AnswerOptions []string `json:"answer_options,omitempty"`
	FreeFormReply *bool `json:"free_form_reply,omitempty"`
}

type WebhookAskQuestionsJobParameters struct {
	AssetId string `json:"asset_id"`
	Questions []WebhookAskQuestionsJobParametersQuestions `json:"questions"`
	LanguageCode *string `json:"language_code,omitempty"`
	MaxFreeFormAnswerLength *int `json:"max_free_form_answer_length,omitempty"`
}

type WebhookAskQuestionsJobStatus string

const (
	WebhookAskQuestionsJobStatusPending WebhookAskQuestionsJobStatus = "pending"
	WebhookAskQuestionsJobStatusProcessing WebhookAskQuestionsJobStatus = "processing"
	WebhookAskQuestionsJobStatusCompleted WebhookAskQuestionsJobStatus = "completed"
	WebhookAskQuestionsJobStatusErrored WebhookAskQuestionsJobStatus = "errored"
	WebhookAskQuestionsJobStatusCancelled WebhookAskQuestionsJobStatus = "cancelled"
)

type WebhookAskQuestionsJobOutputsAnswers struct {
	Question string `json:"question"`
	Answer *string `json:"answer"`
	Confidence float64 `json:"confidence"`
	Reasoning string `json:"reasoning"`
	Skipped bool `json:"skipped"`
}

type WebhookAskQuestionsJobOutputs struct {
	Answers []WebhookAskQuestionsJobOutputsAnswers `json:"answers"`
}

type WebhookAskQuestionsJobErrors struct {
	Type string `json:"type"`
	Message string `json:"message"`
	Retryable *bool `json:"retryable,omitempty"`
}

type WebhookAskQuestionsJobResourcesAssetsMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookAskQuestionsJobResourcesAssetsLinksSelf struct {
	Href string `json:"href"`
}

type WebhookAskQuestionsJobResourcesAssetsLinks struct {
	Self WebhookAskQuestionsJobResourcesAssetsLinksSelf `json:"self"`
}

type WebhookAskQuestionsJobResourcesAssets struct {
	Id string `json:"id"`
	Meta *WebhookAskQuestionsJobResourcesAssetsMeta `json:"meta,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Links WebhookAskQuestionsJobResourcesAssetsLinks `json:"_links"`
}

type WebhookAskQuestionsJobResources struct {
	Assets []WebhookAskQuestionsJobResourcesAssets `json:"assets"`
}

type WebhookAskQuestionsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *WebhookAskQuestionsJobDirective `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow WebhookAskQuestionsJobWorkflow `json:"workflow"`
	Parameters WebhookAskQuestionsJobParameters `json:"parameters"`
	Status WebhookAskQuestionsJobStatus `json:"status"`
	Outputs *WebhookAskQuestionsJobOutputs `json:"outputs,omitempty"`
	Errors []WebhookAskQuestionsJobErrors `json:"errors,omitempty"`
	Resources *WebhookAskQuestionsJobResources `json:"resources,omitempty"`
}

type WebhookEditCaptionsJobDirective struct {
	Id string `json:"id"`
	RunId string `json:"run_id"`
}

type WebhookEditCaptionsJobWorkflow string

const (
	WebhookEditCaptionsJobWorkflowEditCaptions WebhookEditCaptionsJobWorkflow = "edit-captions"
)

type WebhookEditCaptionsJobParametersAutoCensorProfanityDetectionMethod string

const (
	WebhookEditCaptionsJobParametersAutoCensorProfanityDetectionMethodLlm WebhookEditCaptionsJobParametersAutoCensorProfanityDetectionMethod = "llm"
)

type WebhookEditCaptionsJobParametersAutoCensorProfanityMode string

const (
	WebhookEditCaptionsJobParametersAutoCensorProfanityModeBlank WebhookEditCaptionsJobParametersAutoCensorProfanityMode = "blank"
	WebhookEditCaptionsJobParametersAutoCensorProfanityModeRemove WebhookEditCaptionsJobParametersAutoCensorProfanityMode = "remove"
	WebhookEditCaptionsJobParametersAutoCensorProfanityModeMask WebhookEditCaptionsJobParametersAutoCensorProfanityMode = "mask"
)

type WebhookEditCaptionsJobParametersAutoCensorProfanity struct {
	DetectionMethod *WebhookEditCaptionsJobParametersAutoCensorProfanityDetectionMethod `json:"detection_method,omitempty"`
	Mode *WebhookEditCaptionsJobParametersAutoCensorProfanityMode `json:"mode,omitempty"`
	AlwaysCensor []string `json:"always_censor,omitempty"`
	NeverCensor []string `json:"never_censor,omitempty"`
}

type WebhookEditCaptionsJobParametersReplacements struct {
	Find string `json:"find"`
	Replace string `json:"replace"`
	CaseSensitive *bool `json:"case_sensitive,omitempty"`
}

type WebhookEditCaptionsJobParameters struct {
	AssetId string `json:"asset_id"`
	TrackId string `json:"track_id"`
	AutoCensorProfanity *WebhookEditCaptionsJobParametersAutoCensorProfanity `json:"auto_censor_profanity,omitempty"`
	Replacements []WebhookEditCaptionsJobParametersReplacements `json:"replacements,omitempty"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
	DeleteOriginalTrack *bool `json:"delete_original_track,omitempty"`
	TrackNameSuffix *string `json:"track_name_suffix,omitempty"`
}

type WebhookEditCaptionsJobStatus string

const (
	WebhookEditCaptionsJobStatusPending WebhookEditCaptionsJobStatus = "pending"
	WebhookEditCaptionsJobStatusProcessing WebhookEditCaptionsJobStatus = "processing"
	WebhookEditCaptionsJobStatusCompleted WebhookEditCaptionsJobStatus = "completed"
	WebhookEditCaptionsJobStatusErrored WebhookEditCaptionsJobStatus = "errored"
	WebhookEditCaptionsJobStatusCancelled WebhookEditCaptionsJobStatus = "cancelled"
)

type WebhookEditCaptionsJobOutputs struct {
	TotalReplacementCount int `json:"total_replacement_count"`
	UploadedTrackId *string `json:"uploaded_track_id,omitempty"`
	TemporaryVttUrl *string `json:"temporary_vtt_url,omitempty"`
}

type WebhookEditCaptionsJobErrors struct {
	Type string `json:"type"`
	Message string `json:"message"`
	Retryable *bool `json:"retryable,omitempty"`
}

type WebhookEditCaptionsJobResourcesAssetsMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookEditCaptionsJobResourcesAssetsLinksSelf struct {
	Href string `json:"href"`
}

type WebhookEditCaptionsJobResourcesAssetsLinks struct {
	Self WebhookEditCaptionsJobResourcesAssetsLinksSelf `json:"self"`
}

type WebhookEditCaptionsJobResourcesAssets struct {
	Id string `json:"id"`
	Meta *WebhookEditCaptionsJobResourcesAssetsMeta `json:"meta,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Links WebhookEditCaptionsJobResourcesAssetsLinks `json:"_links"`
}

type WebhookEditCaptionsJobResources struct {
	Assets []WebhookEditCaptionsJobResourcesAssets `json:"assets"`
}

type WebhookEditCaptionsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *WebhookEditCaptionsJobDirective `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow WebhookEditCaptionsJobWorkflow `json:"workflow"`
	Parameters WebhookEditCaptionsJobParameters `json:"parameters"`
	Status WebhookEditCaptionsJobStatus `json:"status"`
	Outputs *WebhookEditCaptionsJobOutputs `json:"outputs,omitempty"`
	Errors []WebhookEditCaptionsJobErrors `json:"errors,omitempty"`
	Resources *WebhookEditCaptionsJobResources `json:"resources,omitempty"`
}

type WebhookFindKeyMomentsJobDirective struct {
	Id string `json:"id"`
	RunId string `json:"run_id"`
}

type WebhookFindKeyMomentsJobWorkflow string

const (
	WebhookFindKeyMomentsJobWorkflowFindKeyMoments WebhookFindKeyMomentsJobWorkflow = "find-key-moments"
)

type WebhookFindKeyMomentsJobParametersTargetDurationMs struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategy string

const (
	WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategyStandaloneHooks WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategy = "standalone_hooks"
	WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategyEducationalTakeaways WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategy = "educational_takeaways"
	WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategyStoryBeats WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategy = "story_beats"
	WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategyProductMoments WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategy = "product_moments"
	WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategySpeakerHighlights WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategy = "speaker_highlights"
)

type WebhookFindKeyMomentsJobParametersOutputSteeringTitleStyle string

const (
	WebhookFindKeyMomentsJobParametersOutputSteeringTitleStyleDescriptive WebhookFindKeyMomentsJobParametersOutputSteeringTitleStyle = "descriptive"
	WebhookFindKeyMomentsJobParametersOutputSteeringTitleStylePunchy WebhookFindKeyMomentsJobParametersOutputSteeringTitleStyle = "punchy"
	WebhookFindKeyMomentsJobParametersOutputSteeringTitleStyleEducational WebhookFindKeyMomentsJobParametersOutputSteeringTitleStyle = "educational"
	WebhookFindKeyMomentsJobParametersOutputSteeringTitleStyleSocial WebhookFindKeyMomentsJobParametersOutputSteeringTitleStyle = "social"
)

type WebhookFindKeyMomentsJobParametersOutputSteeringRubricPriorities string

const (
	WebhookFindKeyMomentsJobParametersOutputSteeringRubricPrioritiesClarityInIsolation WebhookFindKeyMomentsJobParametersOutputSteeringRubricPriorities = "clarity_in_isolation"
	WebhookFindKeyMomentsJobParametersOutputSteeringRubricPrioritiesEmotionalIntensity WebhookFindKeyMomentsJobParametersOutputSteeringRubricPriorities = "emotional_intensity"
	WebhookFindKeyMomentsJobParametersOutputSteeringRubricPrioritiesNovelty WebhookFindKeyMomentsJobParametersOutputSteeringRubricPriorities = "novelty"
	WebhookFindKeyMomentsJobParametersOutputSteeringRubricPrioritiesSoundbiteQuality WebhookFindKeyMomentsJobParametersOutputSteeringRubricPriorities = "soundbite_quality"
)

type WebhookFindKeyMomentsJobParametersOutputSteering struct {
	Scope *any `json:"scope,omitempty"`
	SelectionStrategy *WebhookFindKeyMomentsJobParametersOutputSteeringSelectionStrategy `json:"selection_strategy,omitempty"`
	TitleStyle *WebhookFindKeyMomentsJobParametersOutputSteeringTitleStyle `json:"title_style,omitempty"`
	Audience *string `json:"audience,omitempty"`
	BrandTerms []string `json:"brand_terms,omitempty"`
	TopicTaxonomy *any `json:"topic_taxonomy,omitempty"`
	RubricPriorities []WebhookFindKeyMomentsJobParametersOutputSteeringRubricPriorities `json:"rubric_priorities,omitempty"`
}

type WebhookFindKeyMomentsJobParameters struct {
	AssetId string `json:"asset_id"`
	MaxMoments *int `json:"max_moments,omitempty"`
	TargetDurationMs *WebhookFindKeyMomentsJobParametersTargetDurationMs `json:"target_duration_ms,omitempty"`
	OutputSteering *WebhookFindKeyMomentsJobParametersOutputSteering `json:"output_steering,omitempty"`
}

type WebhookFindKeyMomentsJobStatus string

const (
	WebhookFindKeyMomentsJobStatusPending WebhookFindKeyMomentsJobStatus = "pending"
	WebhookFindKeyMomentsJobStatusProcessing WebhookFindKeyMomentsJobStatus = "processing"
	WebhookFindKeyMomentsJobStatusCompleted WebhookFindKeyMomentsJobStatus = "completed"
	WebhookFindKeyMomentsJobStatusErrored WebhookFindKeyMomentsJobStatus = "errored"
	WebhookFindKeyMomentsJobStatusCancelled WebhookFindKeyMomentsJobStatus = "cancelled"
)

type WebhookFindKeyMomentsJobOutputsMomentsCues struct {
	StartMs float64 `json:"start_ms"`
	EndMs float64 `json:"end_ms"`
	Text string `json:"text"`
}

type WebhookFindKeyMomentsJobOutputsMomentsQuotableSegment struct {
	StartMs float64 `json:"start_ms"`
	Text string `json:"text"`
}

type WebhookFindKeyMomentsJobOutputsMomentsNotableVisualConcepts struct {
	Concept string `json:"concept"`
	Score float64 `json:"score"`
	Rationale string `json:"rationale"`
}

type WebhookFindKeyMomentsJobOutputsMoments struct {
	StartMs float64 `json:"start_ms"`
	EndMs float64 `json:"end_ms"`
	Cues []WebhookFindKeyMomentsJobOutputsMomentsCues `json:"cues"`
	OverallScore float64 `json:"overall_score"`
	Title string `json:"title"`
	QuotableSegment *WebhookFindKeyMomentsJobOutputsMomentsQuotableSegment `json:"quotable_segment,omitempty"`
	AudibleNarrative string `json:"audible_narrative"`
	NotableAudibleConcepts []string `json:"notable_audible_concepts"`
	VisualNarrative *string `json:"visual_narrative,omitempty"`
	NotableVisualConcepts []WebhookFindKeyMomentsJobOutputsMomentsNotableVisualConcepts `json:"notable_visual_concepts,omitempty"`
}

type WebhookFindKeyMomentsJobOutputs struct {
	Moments []WebhookFindKeyMomentsJobOutputsMoments `json:"moments"`
}

type WebhookFindKeyMomentsJobErrors struct {
	Type string `json:"type"`
	Message string `json:"message"`
	Retryable *bool `json:"retryable,omitempty"`
}

type WebhookFindKeyMomentsJobResourcesAssetsMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookFindKeyMomentsJobResourcesAssetsLinksSelf struct {
	Href string `json:"href"`
}

type WebhookFindKeyMomentsJobResourcesAssetsLinks struct {
	Self WebhookFindKeyMomentsJobResourcesAssetsLinksSelf `json:"self"`
}

type WebhookFindKeyMomentsJobResourcesAssets struct {
	Id string `json:"id"`
	Meta *WebhookFindKeyMomentsJobResourcesAssetsMeta `json:"meta,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Links WebhookFindKeyMomentsJobResourcesAssetsLinks `json:"_links"`
}

type WebhookFindKeyMomentsJobResources struct {
	Assets []WebhookFindKeyMomentsJobResourcesAssets `json:"assets"`
}

type WebhookFindKeyMomentsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *WebhookFindKeyMomentsJobDirective `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow WebhookFindKeyMomentsJobWorkflow `json:"workflow"`
	Parameters WebhookFindKeyMomentsJobParameters `json:"parameters"`
	Status WebhookFindKeyMomentsJobStatus `json:"status"`
	Outputs *WebhookFindKeyMomentsJobOutputs `json:"outputs,omitempty"`
	Errors []WebhookFindKeyMomentsJobErrors `json:"errors,omitempty"`
	Resources *WebhookFindKeyMomentsJobResources `json:"resources,omitempty"`
}

type WebhookGenerateChaptersJobDirective struct {
	Id string `json:"id"`
	RunId string `json:"run_id"`
}

type WebhookGenerateChaptersJobWorkflow string

const (
	WebhookGenerateChaptersJobWorkflowGenerateChapters WebhookGenerateChaptersJobWorkflow = "generate-chapters"
)

type WebhookGenerateChaptersJobParametersOutputSteeringChapterStyle string

const (
	WebhookGenerateChaptersJobParametersOutputSteeringChapterStyleDescriptive WebhookGenerateChaptersJobParametersOutputSteeringChapterStyle = "descriptive"
	WebhookGenerateChaptersJobParametersOutputSteeringChapterStylePunchy WebhookGenerateChaptersJobParametersOutputSteeringChapterStyle = "punchy"
	WebhookGenerateChaptersJobParametersOutputSteeringChapterStyleEducational WebhookGenerateChaptersJobParametersOutputSteeringChapterStyle = "educational"
	WebhookGenerateChaptersJobParametersOutputSteeringChapterStyleSeo WebhookGenerateChaptersJobParametersOutputSteeringChapterStyle = "seo"
	WebhookGenerateChaptersJobParametersOutputSteeringChapterStylePlatformNeutral WebhookGenerateChaptersJobParametersOutputSteeringChapterStyle = "platform_neutral"
)

type WebhookGenerateChaptersJobParametersOutputSteeringChapterGranularity string

const (
	WebhookGenerateChaptersJobParametersOutputSteeringChapterGranularityCoarse WebhookGenerateChaptersJobParametersOutputSteeringChapterGranularity = "coarse"
	WebhookGenerateChaptersJobParametersOutputSteeringChapterGranularityBalanced WebhookGenerateChaptersJobParametersOutputSteeringChapterGranularity = "balanced"
	WebhookGenerateChaptersJobParametersOutputSteeringChapterGranularityFine WebhookGenerateChaptersJobParametersOutputSteeringChapterGranularity = "fine"
)

type WebhookGenerateChaptersJobParametersOutputSteering struct {
	ChapterStyle *WebhookGenerateChaptersJobParametersOutputSteeringChapterStyle `json:"chapter_style,omitempty"`
	ChapterGranularity *WebhookGenerateChaptersJobParametersOutputSteeringChapterGranularity `json:"chapter_granularity,omitempty"`
	Audience *string `json:"audience,omitempty"`
	BrandTerms []string `json:"brand_terms,omitempty"`
}

type WebhookGenerateChaptersJobParametersPromptOverrides struct {
	Task *string `json:"task,omitempty"`
	OutputFormat *string `json:"output_format,omitempty"`
	ChapterGuidelines *string `json:"chapter_guidelines,omitempty"`
	TitleGuidelines *string `json:"title_guidelines,omitempty"`
}

type WebhookGenerateChaptersJobParameters struct {
	AssetId string `json:"asset_id"`
	LanguageCode *string `json:"language_code,omitempty"`
	OutputLanguageCode *string `json:"output_language_code,omitempty"`
	OutputSteering *WebhookGenerateChaptersJobParametersOutputSteering `json:"output_steering,omitempty"`
	PromptOverrides *WebhookGenerateChaptersJobParametersPromptOverrides `json:"prompt_overrides,omitempty"`
}

type WebhookGenerateChaptersJobStatus string

const (
	WebhookGenerateChaptersJobStatusPending WebhookGenerateChaptersJobStatus = "pending"
	WebhookGenerateChaptersJobStatusProcessing WebhookGenerateChaptersJobStatus = "processing"
	WebhookGenerateChaptersJobStatusCompleted WebhookGenerateChaptersJobStatus = "completed"
	WebhookGenerateChaptersJobStatusErrored WebhookGenerateChaptersJobStatus = "errored"
	WebhookGenerateChaptersJobStatusCancelled WebhookGenerateChaptersJobStatus = "cancelled"
)

type WebhookGenerateChaptersJobOutputsChapters struct {
	StartTime float64 `json:"start_time"`
	Title string `json:"title"`
}

type WebhookGenerateChaptersJobOutputs struct {
	Chapters []WebhookGenerateChaptersJobOutputsChapters `json:"chapters"`
}

type WebhookGenerateChaptersJobErrors struct {
	Type string `json:"type"`
	Message string `json:"message"`
	Retryable *bool `json:"retryable,omitempty"`
}

type WebhookGenerateChaptersJobResourcesAssetsMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookGenerateChaptersJobResourcesAssetsLinksSelf struct {
	Href string `json:"href"`
}

type WebhookGenerateChaptersJobResourcesAssetsLinks struct {
	Self WebhookGenerateChaptersJobResourcesAssetsLinksSelf `json:"self"`
}

type WebhookGenerateChaptersJobResourcesAssets struct {
	Id string `json:"id"`
	Meta *WebhookGenerateChaptersJobResourcesAssetsMeta `json:"meta,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Links WebhookGenerateChaptersJobResourcesAssetsLinks `json:"_links"`
}

type WebhookGenerateChaptersJobResources struct {
	Assets []WebhookGenerateChaptersJobResourcesAssets `json:"assets"`
}

type WebhookGenerateChaptersJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *WebhookGenerateChaptersJobDirective `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow WebhookGenerateChaptersJobWorkflow `json:"workflow"`
	Parameters WebhookGenerateChaptersJobParameters `json:"parameters"`
	Status WebhookGenerateChaptersJobStatus `json:"status"`
	Outputs *WebhookGenerateChaptersJobOutputs `json:"outputs,omitempty"`
	Errors []WebhookGenerateChaptersJobErrors `json:"errors,omitempty"`
	Resources *WebhookGenerateChaptersJobResources `json:"resources,omitempty"`
}

type WebhookModerateJobDirective struct {
	Id string `json:"id"`
	RunId string `json:"run_id"`
}

type WebhookModerateJobWorkflow string

const (
	WebhookModerateJobWorkflowModerate WebhookModerateJobWorkflow = "moderate"
)

type WebhookModerateJobParametersThresholds struct {
	Sexual *float64 `json:"sexual,omitempty"`
	Violence *float64 `json:"violence,omitempty"`
}

type WebhookModerateJobParametersOnFlaggedAction string

const (
	WebhookModerateJobParametersOnFlaggedActionDeletePlaybackIds WebhookModerateJobParametersOnFlaggedAction = "delete_playback_ids"
)

type WebhookModerateJobParametersOnFlagged struct {
	Action WebhookModerateJobParametersOnFlaggedAction `json:"action"`
}

type WebhookModerateJobParameters struct {
	AssetId string `json:"asset_id"`
	LanguageCode *string `json:"language_code,omitempty"`
	Thresholds *WebhookModerateJobParametersThresholds `json:"thresholds,omitempty"`
	SamplingInterval *int `json:"sampling_interval,omitempty"`
	MaxSamples *int `json:"max_samples,omitempty"`
	OnFlagged *WebhookModerateJobParametersOnFlagged `json:"on_flagged,omitempty"`
}

type WebhookModerateJobStatus string

const (
	WebhookModerateJobStatusPending WebhookModerateJobStatus = "pending"
	WebhookModerateJobStatusProcessing WebhookModerateJobStatus = "processing"
	WebhookModerateJobStatusCompleted WebhookModerateJobStatus = "completed"
	WebhookModerateJobStatusErrored WebhookModerateJobStatus = "errored"
	WebhookModerateJobStatusCancelled WebhookModerateJobStatus = "cancelled"
)

type WebhookModerateJobOutputsThumbnailScores struct {
	Time *float64 `json:"time,omitempty"`
	Sexual float64 `json:"sexual"`
	Violence float64 `json:"violence"`
}

type WebhookModerateJobOutputsMaxScores struct {
	Sexual float64 `json:"sexual"`
	Violence float64 `json:"violence"`
}

type WebhookModerateJobOutputsFlaggedActionAction string

const (
	WebhookModerateJobOutputsFlaggedActionActionDeletePlaybackIds WebhookModerateJobOutputsFlaggedActionAction = "delete_playback_ids"
)

type WebhookModerateJobOutputsFlaggedAction struct {
	Action WebhookModerateJobOutputsFlaggedActionAction `json:"action"`
	DeletedPlaybackIds []string `json:"deleted_playback_ids"`
}

type WebhookModerateJobOutputs struct {
	ThumbnailScores []WebhookModerateJobOutputsThumbnailScores `json:"thumbnail_scores"`
	MaxScores WebhookModerateJobOutputsMaxScores `json:"max_scores"`
	ExceedsThreshold bool `json:"exceeds_threshold"`
	FlaggedAction *WebhookModerateJobOutputsFlaggedAction `json:"flagged_action,omitempty"`
}

type WebhookModerateJobErrors struct {
	Type string `json:"type"`
	Message string `json:"message"`
	Retryable *bool `json:"retryable,omitempty"`
}

type WebhookModerateJobResourcesAssetsMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookModerateJobResourcesAssetsLinksSelf struct {
	Href string `json:"href"`
}

type WebhookModerateJobResourcesAssetsLinks struct {
	Self WebhookModerateJobResourcesAssetsLinksSelf `json:"self"`
}

type WebhookModerateJobResourcesAssets struct {
	Id string `json:"id"`
	Meta *WebhookModerateJobResourcesAssetsMeta `json:"meta,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Links WebhookModerateJobResourcesAssetsLinks `json:"_links"`
}

type WebhookModerateJobResources struct {
	Assets []WebhookModerateJobResourcesAssets `json:"assets"`
}

type WebhookModerateJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *WebhookModerateJobDirective `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow WebhookModerateJobWorkflow `json:"workflow"`
	Parameters WebhookModerateJobParameters `json:"parameters"`
	Status WebhookModerateJobStatus `json:"status"`
	Outputs *WebhookModerateJobOutputs `json:"outputs,omitempty"`
	Errors []WebhookModerateJobErrors `json:"errors,omitempty"`
	Resources *WebhookModerateJobResources `json:"resources,omitempty"`
}

type WebhookSummarizeJobDirective struct {
	Id string `json:"id"`
	RunId string `json:"run_id"`
}

type WebhookSummarizeJobWorkflow string

const (
	WebhookSummarizeJobWorkflowSummarize WebhookSummarizeJobWorkflow = "summarize"
)

type WebhookSummarizeJobParametersTone string

const (
	WebhookSummarizeJobParametersToneNeutral WebhookSummarizeJobParametersTone = "neutral"
	WebhookSummarizeJobParametersTonePlayful WebhookSummarizeJobParametersTone = "playful"
	WebhookSummarizeJobParametersToneProfessional WebhookSummarizeJobParametersTone = "professional"
)

type WebhookSummarizeJobParametersOutputSteeringTagTaxonomyValues struct {
	Label string `json:"label"`
	Description *string `json:"description,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
}

type WebhookSummarizeJobParametersOutputSteeringTagTaxonomy struct {
	Name *string `json:"name,omitempty"`
	Values []WebhookSummarizeJobParametersOutputSteeringTagTaxonomyValues `json:"values"`
	AllowOther bool `json:"allow_other"`
}

type WebhookSummarizeJobParametersOutputSteeringSummaryStyle string

const (
	WebhookSummarizeJobParametersOutputSteeringSummaryStyleConcise WebhookSummarizeJobParametersOutputSteeringSummaryStyle = "concise"
	WebhookSummarizeJobParametersOutputSteeringSummaryStyleDetailed WebhookSummarizeJobParametersOutputSteeringSummaryStyle = "detailed"
	WebhookSummarizeJobParametersOutputSteeringSummaryStyleEditorial WebhookSummarizeJobParametersOutputSteeringSummaryStyle = "editorial"
)

type WebhookSummarizeJobParametersOutputSteering struct {
	TagTaxonomy *WebhookSummarizeJobParametersOutputSteeringTagTaxonomy `json:"tag_taxonomy,omitempty"`
	SummaryStyle *WebhookSummarizeJobParametersOutputSteeringSummaryStyle `json:"summary_style,omitempty"`
	Audience *string `json:"audience,omitempty"`
	BrandTerms []string `json:"brand_terms,omitempty"`
}

type WebhookSummarizeJobParametersPromptOverrides struct {
	Task *string `json:"task,omitempty"`
	Title *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Keywords *string `json:"keywords,omitempty"`
	QualityGuidelines *string `json:"quality_guidelines,omitempty"`
}

type WebhookSummarizeJobParameters struct {
	AssetId string `json:"asset_id"`
	Tone *WebhookSummarizeJobParametersTone `json:"tone,omitempty"`
	OutputSteering *WebhookSummarizeJobParametersOutputSteering `json:"output_steering,omitempty"`
	PromptOverrides *WebhookSummarizeJobParametersPromptOverrides `json:"prompt_overrides,omitempty"`
	TitleLength *int `json:"title_length,omitempty"`
	DescriptionLength *int `json:"description_length,omitempty"`
	TagCount *int `json:"tag_count,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	OutputLanguageCode *string `json:"output_language_code,omitempty"`
	UpdateAssetMeta *bool `json:"update_asset_meta,omitempty"`
}

type WebhookSummarizeJobStatus string

const (
	WebhookSummarizeJobStatusPending WebhookSummarizeJobStatus = "pending"
	WebhookSummarizeJobStatusProcessing WebhookSummarizeJobStatus = "processing"
	WebhookSummarizeJobStatusCompleted WebhookSummarizeJobStatus = "completed"
	WebhookSummarizeJobStatusErrored WebhookSummarizeJobStatus = "errored"
	WebhookSummarizeJobStatusCancelled WebhookSummarizeJobStatus = "cancelled"
)

type WebhookSummarizeJobOutputs struct {
	Title string `json:"title"`
	Description string `json:"description"`
	Tags []string `json:"tags"`
}

type WebhookSummarizeJobErrors struct {
	Type string `json:"type"`
	Message string `json:"message"`
	Retryable *bool `json:"retryable,omitempty"`
}

type WebhookSummarizeJobResourcesAssetsMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookSummarizeJobResourcesAssetsLinksSelf struct {
	Href string `json:"href"`
}

type WebhookSummarizeJobResourcesAssetsLinks struct {
	Self WebhookSummarizeJobResourcesAssetsLinksSelf `json:"self"`
}

type WebhookSummarizeJobResourcesAssets struct {
	Id string `json:"id"`
	Meta *WebhookSummarizeJobResourcesAssetsMeta `json:"meta,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Links WebhookSummarizeJobResourcesAssetsLinks `json:"_links"`
}

type WebhookSummarizeJobResources struct {
	Assets []WebhookSummarizeJobResourcesAssets `json:"assets"`
}

type WebhookSummarizeJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *WebhookSummarizeJobDirective `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow WebhookSummarizeJobWorkflow `json:"workflow"`
	Parameters WebhookSummarizeJobParameters `json:"parameters"`
	Status WebhookSummarizeJobStatus `json:"status"`
	Outputs *WebhookSummarizeJobOutputs `json:"outputs,omitempty"`
	Errors []WebhookSummarizeJobErrors `json:"errors,omitempty"`
	Resources *WebhookSummarizeJobResources `json:"resources,omitempty"`
}

type WebhookTranslateCaptionsJobDirective struct {
	Id string `json:"id"`
	RunId string `json:"run_id"`
}

type WebhookTranslateCaptionsJobWorkflow string

const (
	WebhookTranslateCaptionsJobWorkflowTranslateCaptions WebhookTranslateCaptionsJobWorkflow = "translate-captions"
)

type WebhookTranslateCaptionsJobParameters struct {
	AssetId string `json:"asset_id"`
	TrackId string `json:"track_id"`
	ToLanguageCode string `json:"to_language_code"`
	UploadToMux *bool `json:"upload_to_mux,omitempty"`
}

type WebhookTranslateCaptionsJobStatus string

const (
	WebhookTranslateCaptionsJobStatusPending WebhookTranslateCaptionsJobStatus = "pending"
	WebhookTranslateCaptionsJobStatusProcessing WebhookTranslateCaptionsJobStatus = "processing"
	WebhookTranslateCaptionsJobStatusCompleted WebhookTranslateCaptionsJobStatus = "completed"
	WebhookTranslateCaptionsJobStatusErrored WebhookTranslateCaptionsJobStatus = "errored"
	WebhookTranslateCaptionsJobStatusCancelled WebhookTranslateCaptionsJobStatus = "cancelled"
)

type WebhookTranslateCaptionsJobOutputs struct {
	UploadedTrackId *string `json:"uploaded_track_id,omitempty"`
	TemporaryVttUrl *string `json:"temporary_vtt_url,omitempty"`
}

type WebhookTranslateCaptionsJobErrors struct {
	Type string `json:"type"`
	Message string `json:"message"`
	Retryable *bool `json:"retryable,omitempty"`
}

type WebhookTranslateCaptionsJobResourcesAssetsMeta struct {
	Title *string `json:"title,omitempty"`
	CreatorId *string `json:"creator_id,omitempty"`
	ExternalId *string `json:"external_id,omitempty"`
}

type WebhookTranslateCaptionsJobResourcesAssetsLinksSelf struct {
	Href string `json:"href"`
}

type WebhookTranslateCaptionsJobResourcesAssetsLinks struct {
	Self WebhookTranslateCaptionsJobResourcesAssetsLinksSelf `json:"self"`
}

type WebhookTranslateCaptionsJobResourcesAssets struct {
	Id string `json:"id"`
	Meta *WebhookTranslateCaptionsJobResourcesAssetsMeta `json:"meta,omitempty"`
	Passthrough *string `json:"passthrough,omitempty"`
	Links WebhookTranslateCaptionsJobResourcesAssetsLinks `json:"_links"`
}

type WebhookTranslateCaptionsJobResources struct {
	Assets []WebhookTranslateCaptionsJobResourcesAssets `json:"assets"`
}

type WebhookTranslateCaptionsJob struct {
	Id string `json:"id"`
	Passthrough *string `json:"passthrough,omitempty"`
	UnitsConsumed int `json:"units_consumed"`
	Directive *WebhookTranslateCaptionsJobDirective `json:"directive,omitempty"`
	CreatedAt int `json:"created_at"`
	UpdatedAt int `json:"updated_at"`
	Workflow WebhookTranslateCaptionsJobWorkflow `json:"workflow"`
	Parameters WebhookTranslateCaptionsJobParameters `json:"parameters"`
	Status WebhookTranslateCaptionsJobStatus `json:"status"`
	Outputs *WebhookTranslateCaptionsJobOutputs `json:"outputs,omitempty"`
	Errors []WebhookTranslateCaptionsJobErrors `json:"errors,omitempty"`
	Resources *WebhookTranslateCaptionsJobResources `json:"resources,omitempty"`
}

type ListVideoViewsParamOrderDirection string

const (
	ListVideoViewsParamOrderDirectionAsc ListVideoViewsParamOrderDirection = "asc"
	ListVideoViewsParamOrderDirectionDesc ListVideoViewsParamOrderDirection = "desc"
)

type ListDimensionElementsParamOrderBy string

const (
	ListDimensionElementsParamOrderByNegativeImpact ListDimensionElementsParamOrderBy = "negative_impact"
	ListDimensionElementsParamOrderByValue ListDimensionElementsParamOrderBy = "value"
	ListDimensionElementsParamOrderByViews ListDimensionElementsParamOrderBy = "views"
	ListDimensionElementsParamOrderByField ListDimensionElementsParamOrderBy = "field"
)

type ListDimensionElementsParamOrderDirection string

const (
	ListDimensionElementsParamOrderDirectionAsc ListDimensionElementsParamOrderDirection = "asc"
	ListDimensionElementsParamOrderDirectionDesc ListDimensionElementsParamOrderDirection = "desc"
)

type ListBreakdownValuesParamMETRICID string

const (
	ListBreakdownValuesParamMETRICIDAggregateStartupTime ListBreakdownValuesParamMETRICID = "aggregate_startup_time"
	ListBreakdownValuesParamMETRICIDDownscalePercentage ListBreakdownValuesParamMETRICID = "downscale_percentage"
	ListBreakdownValuesParamMETRICIDExitsBeforeVideoStart ListBreakdownValuesParamMETRICID = "exits_before_video_start"
	ListBreakdownValuesParamMETRICIDLiveStreamLatency ListBreakdownValuesParamMETRICID = "live_stream_latency"
	ListBreakdownValuesParamMETRICIDMaxDownscalePercentage ListBreakdownValuesParamMETRICID = "max_downscale_percentage"
	ListBreakdownValuesParamMETRICIDMaxRequestLatency ListBreakdownValuesParamMETRICID = "max_request_latency"
	ListBreakdownValuesParamMETRICIDMaxUpscalePercentage ListBreakdownValuesParamMETRICID = "max_upscale_percentage"
	ListBreakdownValuesParamMETRICIDPageLoadTime ListBreakdownValuesParamMETRICID = "page_load_time"
	ListBreakdownValuesParamMETRICIDPlaybackFailurePercentage ListBreakdownValuesParamMETRICID = "playback_failure_percentage"
	ListBreakdownValuesParamMETRICIDPlaybackSuccessScore ListBreakdownValuesParamMETRICID = "playback_success_score"
	ListBreakdownValuesParamMETRICIDPlayerStartupTime ListBreakdownValuesParamMETRICID = "player_startup_time"
	ListBreakdownValuesParamMETRICIDPlayingTime ListBreakdownValuesParamMETRICID = "playing_time"
	ListBreakdownValuesParamMETRICIDRebufferCount ListBreakdownValuesParamMETRICID = "rebuffer_count"
	ListBreakdownValuesParamMETRICIDRebufferDuration ListBreakdownValuesParamMETRICID = "rebuffer_duration"
	ListBreakdownValuesParamMETRICIDRebufferFrequency ListBreakdownValuesParamMETRICID = "rebuffer_frequency"
	ListBreakdownValuesParamMETRICIDRebufferPercentage ListBreakdownValuesParamMETRICID = "rebuffer_percentage"
	ListBreakdownValuesParamMETRICIDRequestLatency ListBreakdownValuesParamMETRICID = "request_latency"
	ListBreakdownValuesParamMETRICIDRequestThroughput ListBreakdownValuesParamMETRICID = "request_throughput"
	ListBreakdownValuesParamMETRICIDRebufferScore ListBreakdownValuesParamMETRICID = "rebuffer_score"
	ListBreakdownValuesParamMETRICIDRequestsForFirstPreroll ListBreakdownValuesParamMETRICID = "requests_for_first_preroll"
	ListBreakdownValuesParamMETRICIDSeekLatency ListBreakdownValuesParamMETRICID = "seek_latency"
	ListBreakdownValuesParamMETRICIDStartupTimeScore ListBreakdownValuesParamMETRICID = "startup_time_score"
	ListBreakdownValuesParamMETRICIDUniqueViewers ListBreakdownValuesParamMETRICID = "unique_viewers"
	ListBreakdownValuesParamMETRICIDUpscalePercentage ListBreakdownValuesParamMETRICID = "upscale_percentage"
	ListBreakdownValuesParamMETRICIDVideoQualityScore ListBreakdownValuesParamMETRICID = "video_quality_score"
	ListBreakdownValuesParamMETRICIDVideoStartupPrerollLoadTime ListBreakdownValuesParamMETRICID = "video_startup_preroll_load_time"
	ListBreakdownValuesParamMETRICIDVideoStartupPrerollRequestTime ListBreakdownValuesParamMETRICID = "video_startup_preroll_request_time"
	ListBreakdownValuesParamMETRICIDVideoStartupTime ListBreakdownValuesParamMETRICID = "video_startup_time"
	ListBreakdownValuesParamMETRICIDViewerExperienceScore ListBreakdownValuesParamMETRICID = "viewer_experience_score"
	ListBreakdownValuesParamMETRICIDViews ListBreakdownValuesParamMETRICID = "views"
	ListBreakdownValuesParamMETRICIDWeightedAverageBitrate ListBreakdownValuesParamMETRICID = "weighted_average_bitrate"
	ListBreakdownValuesParamMETRICIDVideoStartupFailurePercentage ListBreakdownValuesParamMETRICID = "video_startup_failure_percentage"
	ListBreakdownValuesParamMETRICIDAdAttemptCount ListBreakdownValuesParamMETRICID = "ad_attempt_count"
	ListBreakdownValuesParamMETRICIDAdBreakCount ListBreakdownValuesParamMETRICID = "ad_break_count"
	ListBreakdownValuesParamMETRICIDAdBreakErrorCount ListBreakdownValuesParamMETRICID = "ad_break_error_count"
	ListBreakdownValuesParamMETRICIDAdBreakErrorPercentage ListBreakdownValuesParamMETRICID = "ad_break_error_percentage"
	ListBreakdownValuesParamMETRICIDAdErrorCount ListBreakdownValuesParamMETRICID = "ad_error_count"
	ListBreakdownValuesParamMETRICIDAdErrorPercentage ListBreakdownValuesParamMETRICID = "ad_error_percentage"
	ListBreakdownValuesParamMETRICIDAdExitBeforeStartCount ListBreakdownValuesParamMETRICID = "ad_exit_before_start_count"
	ListBreakdownValuesParamMETRICIDAdExitBeforeStartPercentage ListBreakdownValuesParamMETRICID = "ad_exit_before_start_percentage"
	ListBreakdownValuesParamMETRICIDAdImpressionCount ListBreakdownValuesParamMETRICID = "ad_impression_count"
	ListBreakdownValuesParamMETRICIDAdStartupErrorCount ListBreakdownValuesParamMETRICID = "ad_startup_error_count"
	ListBreakdownValuesParamMETRICIDAdStartupErrorPercentage ListBreakdownValuesParamMETRICID = "ad_startup_error_percentage"
	ListBreakdownValuesParamMETRICIDPlaybackBusinessExceptionPercentage ListBreakdownValuesParamMETRICID = "playback_business_exception_percentage"
	ListBreakdownValuesParamMETRICIDVideoStartupBusinessExceptionPercentage ListBreakdownValuesParamMETRICID = "video_startup_business_exception_percentage"
	ListBreakdownValuesParamMETRICIDViewContentStartupTime ListBreakdownValuesParamMETRICID = "view_content_startup_time"
	ListBreakdownValuesParamMETRICIDAdPrerollStartupTime ListBreakdownValuesParamMETRICID = "ad_preroll_startup_time"
	ListBreakdownValuesParamMETRICIDViewDroppedPercentage ListBreakdownValuesParamMETRICID = "view_dropped_percentage"
	ListBreakdownValuesParamMETRICIDRenditionChangeCount ListBreakdownValuesParamMETRICID = "rendition_change_count"
	ListBreakdownValuesParamMETRICIDRenditionUpshiftCount ListBreakdownValuesParamMETRICID = "rendition_upshift_count"
	ListBreakdownValuesParamMETRICIDRenditionDownshiftCount ListBreakdownValuesParamMETRICID = "rendition_downshift_count"
)

type ListBreakdownValuesParamGroupBy string

const (
	ListBreakdownValuesParamGroupByAsn ListBreakdownValuesParamGroupBy = "asn"
	ListBreakdownValuesParamGroupByAssetId ListBreakdownValuesParamGroupBy = "asset_id"
	ListBreakdownValuesParamGroupByBrowser ListBreakdownValuesParamGroupBy = "browser"
	ListBreakdownValuesParamGroupByBrowserVersion ListBreakdownValuesParamGroupBy = "browser_version"
	ListBreakdownValuesParamGroupByCdn ListBreakdownValuesParamGroupBy = "cdn"
	ListBreakdownValuesParamGroupByContinentCode ListBreakdownValuesParamGroupBy = "continent_code"
	ListBreakdownValuesParamGroupByCountry ListBreakdownValuesParamGroupBy = "country"
	ListBreakdownValuesParamGroupByCustom1 ListBreakdownValuesParamGroupBy = "custom_1"
	ListBreakdownValuesParamGroupByCustom2 ListBreakdownValuesParamGroupBy = "custom_2"
	ListBreakdownValuesParamGroupByCustom3 ListBreakdownValuesParamGroupBy = "custom_3"
	ListBreakdownValuesParamGroupByCustom4 ListBreakdownValuesParamGroupBy = "custom_4"
	ListBreakdownValuesParamGroupByCustom5 ListBreakdownValuesParamGroupBy = "custom_5"
	ListBreakdownValuesParamGroupByCustom6 ListBreakdownValuesParamGroupBy = "custom_6"
	ListBreakdownValuesParamGroupByCustom7 ListBreakdownValuesParamGroupBy = "custom_7"
	ListBreakdownValuesParamGroupByCustom8 ListBreakdownValuesParamGroupBy = "custom_8"
	ListBreakdownValuesParamGroupByCustom9 ListBreakdownValuesParamGroupBy = "custom_9"
	ListBreakdownValuesParamGroupByCustom10 ListBreakdownValuesParamGroupBy = "custom_10"
	ListBreakdownValuesParamGroupByExitBeforeVideoStart ListBreakdownValuesParamGroupBy = "exit_before_video_start"
	ListBreakdownValuesParamGroupByExperimentName ListBreakdownValuesParamGroupBy = "experiment_name"
	ListBreakdownValuesParamGroupByLiveStreamId ListBreakdownValuesParamGroupBy = "live_stream_id"
	ListBreakdownValuesParamGroupByOperatingSystem ListBreakdownValuesParamGroupBy = "operating_system"
	ListBreakdownValuesParamGroupByOperatingSystemVersion ListBreakdownValuesParamGroupBy = "operating_system_version"
	ListBreakdownValuesParamGroupByPageType ListBreakdownValuesParamGroupBy = "page_type"
	ListBreakdownValuesParamGroupByPageUrl ListBreakdownValuesParamGroupBy = "page_url"
	ListBreakdownValuesParamGroupByPlaybackFailure ListBreakdownValuesParamGroupBy = "playback_failure"
	ListBreakdownValuesParamGroupByPlaybackBusinessException ListBreakdownValuesParamGroupBy = "playback_business_exception"
	ListBreakdownValuesParamGroupByPlaybackId ListBreakdownValuesParamGroupBy = "playback_id"
	ListBreakdownValuesParamGroupByPlayerAutoplay ListBreakdownValuesParamGroupBy = "player_autoplay"
	ListBreakdownValuesParamGroupByPlayerErrorCode ListBreakdownValuesParamGroupBy = "player_error_code"
	ListBreakdownValuesParamGroupByPlayerMuxPluginName ListBreakdownValuesParamGroupBy = "player_mux_plugin_name"
	ListBreakdownValuesParamGroupByPlayerMuxPluginVersion ListBreakdownValuesParamGroupBy = "player_mux_plugin_version"
	ListBreakdownValuesParamGroupByPlayerName ListBreakdownValuesParamGroupBy = "player_name"
	ListBreakdownValuesParamGroupByPlayerPreload ListBreakdownValuesParamGroupBy = "player_preload"
	ListBreakdownValuesParamGroupByPlayerRemotePlayed ListBreakdownValuesParamGroupBy = "player_remote_played"
	ListBreakdownValuesParamGroupByPlayerSoftware ListBreakdownValuesParamGroupBy = "player_software"
	ListBreakdownValuesParamGroupByPlayerSoftwareVersion ListBreakdownValuesParamGroupBy = "player_software_version"
	ListBreakdownValuesParamGroupByPlayerVersion ListBreakdownValuesParamGroupBy = "player_version"
	ListBreakdownValuesParamGroupByPrerollAdAssetHostname ListBreakdownValuesParamGroupBy = "preroll_ad_asset_hostname"
	ListBreakdownValuesParamGroupByPrerollAdTagHostname ListBreakdownValuesParamGroupBy = "preroll_ad_tag_hostname"
	ListBreakdownValuesParamGroupByPrerollPlayed ListBreakdownValuesParamGroupBy = "preroll_played"
	ListBreakdownValuesParamGroupByPrerollRequested ListBreakdownValuesParamGroupBy = "preroll_requested"
	ListBreakdownValuesParamGroupByRegion ListBreakdownValuesParamGroupBy = "region"
	ListBreakdownValuesParamGroupBySourceHostname ListBreakdownValuesParamGroupBy = "source_hostname"
	ListBreakdownValuesParamGroupBySourceType ListBreakdownValuesParamGroupBy = "source_type"
	ListBreakdownValuesParamGroupByStreamType ListBreakdownValuesParamGroupBy = "stream_type"
	ListBreakdownValuesParamGroupBySubPropertyId ListBreakdownValuesParamGroupBy = "sub_property_id"
	ListBreakdownValuesParamGroupByVideoContentType ListBreakdownValuesParamGroupBy = "video_content_type"
	ListBreakdownValuesParamGroupByVideoEncodingVariant ListBreakdownValuesParamGroupBy = "video_encoding_variant"
	ListBreakdownValuesParamGroupByVideoId ListBreakdownValuesParamGroupBy = "video_id"
	ListBreakdownValuesParamGroupByVideoSeries ListBreakdownValuesParamGroupBy = "video_series"
	ListBreakdownValuesParamGroupByVideoStartupBusinessException ListBreakdownValuesParamGroupBy = "video_startup_business_exception"
	ListBreakdownValuesParamGroupByVideoStartupFailure ListBreakdownValuesParamGroupBy = "video_startup_failure"
	ListBreakdownValuesParamGroupByVideoTitle ListBreakdownValuesParamGroupBy = "video_title"
	ListBreakdownValuesParamGroupByViewDrmType ListBreakdownValuesParamGroupBy = "view_drm_type"
	ListBreakdownValuesParamGroupByViewHasAd ListBreakdownValuesParamGroupBy = "view_has_ad"
	ListBreakdownValuesParamGroupByViewSessionId ListBreakdownValuesParamGroupBy = "view_session_id"
	ListBreakdownValuesParamGroupByViewerConnectionType ListBreakdownValuesParamGroupBy = "viewer_connection_type"
	ListBreakdownValuesParamGroupByViewerDeviceCategory ListBreakdownValuesParamGroupBy = "viewer_device_category"
	ListBreakdownValuesParamGroupByViewerDeviceManufacturer ListBreakdownValuesParamGroupBy = "viewer_device_manufacturer"
	ListBreakdownValuesParamGroupByViewerDeviceModel ListBreakdownValuesParamGroupBy = "viewer_device_model"
	ListBreakdownValuesParamGroupByViewerDeviceName ListBreakdownValuesParamGroupBy = "viewer_device_name"
	ListBreakdownValuesParamGroupByViewerUserId ListBreakdownValuesParamGroupBy = "viewer_user_id"
	ListBreakdownValuesParamGroupByAdPlaybackFailure ListBreakdownValuesParamGroupBy = "ad_playback_failure"
	ListBreakdownValuesParamGroupByContentPlaybackFailure ListBreakdownValuesParamGroupBy = "content_playback_failure"
	ListBreakdownValuesParamGroupByViewDropped ListBreakdownValuesParamGroupBy = "view_dropped"
	ListBreakdownValuesParamGroupByClientApplicationName ListBreakdownValuesParamGroupBy = "client_application_name"
	ListBreakdownValuesParamGroupByClientApplicationVersion ListBreakdownValuesParamGroupBy = "client_application_version"
	ListBreakdownValuesParamGroupByVideoAffiliate ListBreakdownValuesParamGroupBy = "video_affiliate"
	ListBreakdownValuesParamGroupByViewerPlan ListBreakdownValuesParamGroupBy = "viewer_plan"
	ListBreakdownValuesParamGroupByViewerPlanStatus ListBreakdownValuesParamGroupBy = "viewer_plan_status"
	ListBreakdownValuesParamGroupByViewerPlanCategory ListBreakdownValuesParamGroupBy = "viewer_plan_category"
	ListBreakdownValuesParamGroupByViewDrmLevel ListBreakdownValuesParamGroupBy = "view_drm_level"
	ListBreakdownValuesParamGroupByVideoBrand ListBreakdownValuesParamGroupBy = "video_brand"
	ListBreakdownValuesParamGroupByUsedPip ListBreakdownValuesParamGroupBy = "used_pip"
	ListBreakdownValuesParamGroupByTimeShiftEnabled ListBreakdownValuesParamGroupBy = "time_shift_enabled"
	ListBreakdownValuesParamGroupByUsedCaptions ListBreakdownValuesParamGroupBy = "used_captions"
	ListBreakdownValuesParamGroupByVideoCodec ListBreakdownValuesParamGroupBy = "video_codec"
	ListBreakdownValuesParamGroupByAudioCodec ListBreakdownValuesParamGroupBy = "audio_codec"
	ListBreakdownValuesParamGroupByVideoDynamicRangeType ListBreakdownValuesParamGroupBy = "video_dynamic_range_type"
	ListBreakdownValuesParamGroupByViewCdnEdgePop ListBreakdownValuesParamGroupBy = "view_cdn_edge_pop"
	ListBreakdownValuesParamGroupByViewCdnOrigin ListBreakdownValuesParamGroupBy = "view_cdn_origin"
	ListBreakdownValuesParamGroupByVideoCreatorId ListBreakdownValuesParamGroupBy = "video_creator_id"
	ListBreakdownValuesParamGroupByVideoCdnTrace ListBreakdownValuesParamGroupBy = "video_cdn_trace"
	ListBreakdownValuesParamGroupByVideoSourceHeightInitial ListBreakdownValuesParamGroupBy = "video_source_height_initial"
	ListBreakdownValuesParamGroupByVideoSourceWidthInitial ListBreakdownValuesParamGroupBy = "video_source_width_initial"
	ListBreakdownValuesParamGroupByVideoSourceBitrateInitial ListBreakdownValuesParamGroupBy = "video_source_bitrate_initial"
	ListBreakdownValuesParamGroupByVideoCodecInitial ListBreakdownValuesParamGroupBy = "video_codec_initial"
	ListBreakdownValuesParamGroupByAudioCodecInitial ListBreakdownValuesParamGroupBy = "audio_codec_initial"
	ListBreakdownValuesParamGroupByVideoSourceFpsInitial ListBreakdownValuesParamGroupBy = "video_source_fps_initial"
	ListBreakdownValuesParamGroupByVideoDynamicRangeTypeInitial ListBreakdownValuesParamGroupBy = "video_dynamic_range_type_initial"
	ListBreakdownValuesParamGroupByVideoSourceFps ListBreakdownValuesParamGroupBy = "video_source_fps"
	ListBreakdownValuesParamGroupByVideoSourceBitrate ListBreakdownValuesParamGroupBy = "video_source_bitrate"
	ListBreakdownValuesParamGroupByVideoSourceHeight ListBreakdownValuesParamGroupBy = "video_source_height"
	ListBreakdownValuesParamGroupByVideoSourceWidth ListBreakdownValuesParamGroupBy = "video_source_width"
)

type ListBreakdownValuesParamMeasurement string

const (
	ListBreakdownValuesParamMeasurement_95th ListBreakdownValuesParamMeasurement = "95th"
	ListBreakdownValuesParamMeasurementMedian ListBreakdownValuesParamMeasurement = "median"
	ListBreakdownValuesParamMeasurementAvg ListBreakdownValuesParamMeasurement = "avg"
	ListBreakdownValuesParamMeasurementCount ListBreakdownValuesParamMeasurement = "count"
	ListBreakdownValuesParamMeasurementSum ListBreakdownValuesParamMeasurement = "sum"
)

type ListBreakdownValuesParamOrderBy string

const (
	ListBreakdownValuesParamOrderByNegativeImpact ListBreakdownValuesParamOrderBy = "negative_impact"
	ListBreakdownValuesParamOrderByValue ListBreakdownValuesParamOrderBy = "value"
	ListBreakdownValuesParamOrderByViews ListBreakdownValuesParamOrderBy = "views"
	ListBreakdownValuesParamOrderByField ListBreakdownValuesParamOrderBy = "field"
)

type ListBreakdownValuesParamOrderDirection string

const (
	ListBreakdownValuesParamOrderDirectionAsc ListBreakdownValuesParamOrderDirection = "asc"
	ListBreakdownValuesParamOrderDirectionDesc ListBreakdownValuesParamOrderDirection = "desc"
)

type GetOverallValuesParamMETRICID string

const (
	GetOverallValuesParamMETRICIDAggregateStartupTime GetOverallValuesParamMETRICID = "aggregate_startup_time"
	GetOverallValuesParamMETRICIDDownscalePercentage GetOverallValuesParamMETRICID = "downscale_percentage"
	GetOverallValuesParamMETRICIDExitsBeforeVideoStart GetOverallValuesParamMETRICID = "exits_before_video_start"
	GetOverallValuesParamMETRICIDLiveStreamLatency GetOverallValuesParamMETRICID = "live_stream_latency"
	GetOverallValuesParamMETRICIDMaxDownscalePercentage GetOverallValuesParamMETRICID = "max_downscale_percentage"
	GetOverallValuesParamMETRICIDMaxRequestLatency GetOverallValuesParamMETRICID = "max_request_latency"
	GetOverallValuesParamMETRICIDMaxUpscalePercentage GetOverallValuesParamMETRICID = "max_upscale_percentage"
	GetOverallValuesParamMETRICIDPageLoadTime GetOverallValuesParamMETRICID = "page_load_time"
	GetOverallValuesParamMETRICIDPlaybackFailurePercentage GetOverallValuesParamMETRICID = "playback_failure_percentage"
	GetOverallValuesParamMETRICIDPlaybackSuccessScore GetOverallValuesParamMETRICID = "playback_success_score"
	GetOverallValuesParamMETRICIDPlayerStartupTime GetOverallValuesParamMETRICID = "player_startup_time"
	GetOverallValuesParamMETRICIDPlayingTime GetOverallValuesParamMETRICID = "playing_time"
	GetOverallValuesParamMETRICIDRebufferCount GetOverallValuesParamMETRICID = "rebuffer_count"
	GetOverallValuesParamMETRICIDRebufferDuration GetOverallValuesParamMETRICID = "rebuffer_duration"
	GetOverallValuesParamMETRICIDRebufferFrequency GetOverallValuesParamMETRICID = "rebuffer_frequency"
	GetOverallValuesParamMETRICIDRebufferPercentage GetOverallValuesParamMETRICID = "rebuffer_percentage"
	GetOverallValuesParamMETRICIDRequestLatency GetOverallValuesParamMETRICID = "request_latency"
	GetOverallValuesParamMETRICIDRequestThroughput GetOverallValuesParamMETRICID = "request_throughput"
	GetOverallValuesParamMETRICIDRebufferScore GetOverallValuesParamMETRICID = "rebuffer_score"
	GetOverallValuesParamMETRICIDRequestsForFirstPreroll GetOverallValuesParamMETRICID = "requests_for_first_preroll"
	GetOverallValuesParamMETRICIDSeekLatency GetOverallValuesParamMETRICID = "seek_latency"
	GetOverallValuesParamMETRICIDStartupTimeScore GetOverallValuesParamMETRICID = "startup_time_score"
	GetOverallValuesParamMETRICIDUniqueViewers GetOverallValuesParamMETRICID = "unique_viewers"
	GetOverallValuesParamMETRICIDUpscalePercentage GetOverallValuesParamMETRICID = "upscale_percentage"
	GetOverallValuesParamMETRICIDVideoQualityScore GetOverallValuesParamMETRICID = "video_quality_score"
	GetOverallValuesParamMETRICIDVideoStartupPrerollLoadTime GetOverallValuesParamMETRICID = "video_startup_preroll_load_time"
	GetOverallValuesParamMETRICIDVideoStartupPrerollRequestTime GetOverallValuesParamMETRICID = "video_startup_preroll_request_time"
	GetOverallValuesParamMETRICIDVideoStartupTime GetOverallValuesParamMETRICID = "video_startup_time"
	GetOverallValuesParamMETRICIDViewerExperienceScore GetOverallValuesParamMETRICID = "viewer_experience_score"
	GetOverallValuesParamMETRICIDViews GetOverallValuesParamMETRICID = "views"
	GetOverallValuesParamMETRICIDWeightedAverageBitrate GetOverallValuesParamMETRICID = "weighted_average_bitrate"
	GetOverallValuesParamMETRICIDVideoStartupFailurePercentage GetOverallValuesParamMETRICID = "video_startup_failure_percentage"
	GetOverallValuesParamMETRICIDAdAttemptCount GetOverallValuesParamMETRICID = "ad_attempt_count"
	GetOverallValuesParamMETRICIDAdBreakCount GetOverallValuesParamMETRICID = "ad_break_count"
	GetOverallValuesParamMETRICIDAdBreakErrorCount GetOverallValuesParamMETRICID = "ad_break_error_count"
	GetOverallValuesParamMETRICIDAdBreakErrorPercentage GetOverallValuesParamMETRICID = "ad_break_error_percentage"
	GetOverallValuesParamMETRICIDAdErrorCount GetOverallValuesParamMETRICID = "ad_error_count"
	GetOverallValuesParamMETRICIDAdErrorPercentage GetOverallValuesParamMETRICID = "ad_error_percentage"
	GetOverallValuesParamMETRICIDAdExitBeforeStartCount GetOverallValuesParamMETRICID = "ad_exit_before_start_count"
	GetOverallValuesParamMETRICIDAdExitBeforeStartPercentage GetOverallValuesParamMETRICID = "ad_exit_before_start_percentage"
	GetOverallValuesParamMETRICIDAdImpressionCount GetOverallValuesParamMETRICID = "ad_impression_count"
	GetOverallValuesParamMETRICIDAdStartupErrorCount GetOverallValuesParamMETRICID = "ad_startup_error_count"
	GetOverallValuesParamMETRICIDAdStartupErrorPercentage GetOverallValuesParamMETRICID = "ad_startup_error_percentage"
	GetOverallValuesParamMETRICIDPlaybackBusinessExceptionPercentage GetOverallValuesParamMETRICID = "playback_business_exception_percentage"
	GetOverallValuesParamMETRICIDVideoStartupBusinessExceptionPercentage GetOverallValuesParamMETRICID = "video_startup_business_exception_percentage"
	GetOverallValuesParamMETRICIDViewContentStartupTime GetOverallValuesParamMETRICID = "view_content_startup_time"
	GetOverallValuesParamMETRICIDAdPrerollStartupTime GetOverallValuesParamMETRICID = "ad_preroll_startup_time"
	GetOverallValuesParamMETRICIDViewDroppedPercentage GetOverallValuesParamMETRICID = "view_dropped_percentage"
	GetOverallValuesParamMETRICIDRenditionChangeCount GetOverallValuesParamMETRICID = "rendition_change_count"
	GetOverallValuesParamMETRICIDRenditionUpshiftCount GetOverallValuesParamMETRICID = "rendition_upshift_count"
	GetOverallValuesParamMETRICIDRenditionDownshiftCount GetOverallValuesParamMETRICID = "rendition_downshift_count"
)

type GetOverallValuesParamMeasurement string

const (
	GetOverallValuesParamMeasurement_95th GetOverallValuesParamMeasurement = "95th"
	GetOverallValuesParamMeasurementMedian GetOverallValuesParamMeasurement = "median"
	GetOverallValuesParamMeasurementAvg GetOverallValuesParamMeasurement = "avg"
	GetOverallValuesParamMeasurementCount GetOverallValuesParamMeasurement = "count"
	GetOverallValuesParamMeasurementSum GetOverallValuesParamMeasurement = "sum"
)

type ListInsightsParamMETRICID string

const (
	ListInsightsParamMETRICIDAggregateStartupTime ListInsightsParamMETRICID = "aggregate_startup_time"
	ListInsightsParamMETRICIDDownscalePercentage ListInsightsParamMETRICID = "downscale_percentage"
	ListInsightsParamMETRICIDExitsBeforeVideoStart ListInsightsParamMETRICID = "exits_before_video_start"
	ListInsightsParamMETRICIDLiveStreamLatency ListInsightsParamMETRICID = "live_stream_latency"
	ListInsightsParamMETRICIDMaxDownscalePercentage ListInsightsParamMETRICID = "max_downscale_percentage"
	ListInsightsParamMETRICIDMaxRequestLatency ListInsightsParamMETRICID = "max_request_latency"
	ListInsightsParamMETRICIDMaxUpscalePercentage ListInsightsParamMETRICID = "max_upscale_percentage"
	ListInsightsParamMETRICIDPageLoadTime ListInsightsParamMETRICID = "page_load_time"
	ListInsightsParamMETRICIDPlaybackFailurePercentage ListInsightsParamMETRICID = "playback_failure_percentage"
	ListInsightsParamMETRICIDPlaybackSuccessScore ListInsightsParamMETRICID = "playback_success_score"
	ListInsightsParamMETRICIDPlayerStartupTime ListInsightsParamMETRICID = "player_startup_time"
	ListInsightsParamMETRICIDPlayingTime ListInsightsParamMETRICID = "playing_time"
	ListInsightsParamMETRICIDRebufferCount ListInsightsParamMETRICID = "rebuffer_count"
	ListInsightsParamMETRICIDRebufferDuration ListInsightsParamMETRICID = "rebuffer_duration"
	ListInsightsParamMETRICIDRebufferFrequency ListInsightsParamMETRICID = "rebuffer_frequency"
	ListInsightsParamMETRICIDRebufferPercentage ListInsightsParamMETRICID = "rebuffer_percentage"
	ListInsightsParamMETRICIDRequestLatency ListInsightsParamMETRICID = "request_latency"
	ListInsightsParamMETRICIDRequestThroughput ListInsightsParamMETRICID = "request_throughput"
	ListInsightsParamMETRICIDRebufferScore ListInsightsParamMETRICID = "rebuffer_score"
	ListInsightsParamMETRICIDRequestsForFirstPreroll ListInsightsParamMETRICID = "requests_for_first_preroll"
	ListInsightsParamMETRICIDSeekLatency ListInsightsParamMETRICID = "seek_latency"
	ListInsightsParamMETRICIDStartupTimeScore ListInsightsParamMETRICID = "startup_time_score"
	ListInsightsParamMETRICIDUniqueViewers ListInsightsParamMETRICID = "unique_viewers"
	ListInsightsParamMETRICIDUpscalePercentage ListInsightsParamMETRICID = "upscale_percentage"
	ListInsightsParamMETRICIDVideoQualityScore ListInsightsParamMETRICID = "video_quality_score"
	ListInsightsParamMETRICIDVideoStartupPrerollLoadTime ListInsightsParamMETRICID = "video_startup_preroll_load_time"
	ListInsightsParamMETRICIDVideoStartupPrerollRequestTime ListInsightsParamMETRICID = "video_startup_preroll_request_time"
	ListInsightsParamMETRICIDVideoStartupTime ListInsightsParamMETRICID = "video_startup_time"
	ListInsightsParamMETRICIDViewerExperienceScore ListInsightsParamMETRICID = "viewer_experience_score"
	ListInsightsParamMETRICIDViews ListInsightsParamMETRICID = "views"
	ListInsightsParamMETRICIDWeightedAverageBitrate ListInsightsParamMETRICID = "weighted_average_bitrate"
	ListInsightsParamMETRICIDVideoStartupFailurePercentage ListInsightsParamMETRICID = "video_startup_failure_percentage"
	ListInsightsParamMETRICIDAdAttemptCount ListInsightsParamMETRICID = "ad_attempt_count"
	ListInsightsParamMETRICIDAdBreakCount ListInsightsParamMETRICID = "ad_break_count"
	ListInsightsParamMETRICIDAdBreakErrorCount ListInsightsParamMETRICID = "ad_break_error_count"
	ListInsightsParamMETRICIDAdBreakErrorPercentage ListInsightsParamMETRICID = "ad_break_error_percentage"
	ListInsightsParamMETRICIDAdErrorCount ListInsightsParamMETRICID = "ad_error_count"
	ListInsightsParamMETRICIDAdErrorPercentage ListInsightsParamMETRICID = "ad_error_percentage"
	ListInsightsParamMETRICIDAdExitBeforeStartCount ListInsightsParamMETRICID = "ad_exit_before_start_count"
	ListInsightsParamMETRICIDAdExitBeforeStartPercentage ListInsightsParamMETRICID = "ad_exit_before_start_percentage"
	ListInsightsParamMETRICIDAdImpressionCount ListInsightsParamMETRICID = "ad_impression_count"
	ListInsightsParamMETRICIDAdStartupErrorCount ListInsightsParamMETRICID = "ad_startup_error_count"
	ListInsightsParamMETRICIDAdStartupErrorPercentage ListInsightsParamMETRICID = "ad_startup_error_percentage"
	ListInsightsParamMETRICIDPlaybackBusinessExceptionPercentage ListInsightsParamMETRICID = "playback_business_exception_percentage"
	ListInsightsParamMETRICIDVideoStartupBusinessExceptionPercentage ListInsightsParamMETRICID = "video_startup_business_exception_percentage"
	ListInsightsParamMETRICIDViewContentStartupTime ListInsightsParamMETRICID = "view_content_startup_time"
	ListInsightsParamMETRICIDAdPrerollStartupTime ListInsightsParamMETRICID = "ad_preroll_startup_time"
	ListInsightsParamMETRICIDViewDroppedPercentage ListInsightsParamMETRICID = "view_dropped_percentage"
	ListInsightsParamMETRICIDRenditionChangeCount ListInsightsParamMETRICID = "rendition_change_count"
	ListInsightsParamMETRICIDRenditionUpshiftCount ListInsightsParamMETRICID = "rendition_upshift_count"
	ListInsightsParamMETRICIDRenditionDownshiftCount ListInsightsParamMETRICID = "rendition_downshift_count"
)

type ListInsightsParamMeasurement string

const (
	ListInsightsParamMeasurement_95th ListInsightsParamMeasurement = "95th"
	ListInsightsParamMeasurementMedian ListInsightsParamMeasurement = "median"
	ListInsightsParamMeasurementAvg ListInsightsParamMeasurement = "avg"
	ListInsightsParamMeasurementCount ListInsightsParamMeasurement = "count"
	ListInsightsParamMeasurementSum ListInsightsParamMeasurement = "sum"
)

type ListInsightsParamOrderDirection string

const (
	ListInsightsParamOrderDirectionAsc ListInsightsParamOrderDirection = "asc"
	ListInsightsParamOrderDirectionDesc ListInsightsParamOrderDirection = "desc"
)

type GetMetricTimeseriesDataParamMETRICID string

const (
	GetMetricTimeseriesDataParamMETRICIDAggregateStartupTime GetMetricTimeseriesDataParamMETRICID = "aggregate_startup_time"
	GetMetricTimeseriesDataParamMETRICIDDownscalePercentage GetMetricTimeseriesDataParamMETRICID = "downscale_percentage"
	GetMetricTimeseriesDataParamMETRICIDExitsBeforeVideoStart GetMetricTimeseriesDataParamMETRICID = "exits_before_video_start"
	GetMetricTimeseriesDataParamMETRICIDLiveStreamLatency GetMetricTimeseriesDataParamMETRICID = "live_stream_latency"
	GetMetricTimeseriesDataParamMETRICIDMaxDownscalePercentage GetMetricTimeseriesDataParamMETRICID = "max_downscale_percentage"
	GetMetricTimeseriesDataParamMETRICIDMaxRequestLatency GetMetricTimeseriesDataParamMETRICID = "max_request_latency"
	GetMetricTimeseriesDataParamMETRICIDMaxUpscalePercentage GetMetricTimeseriesDataParamMETRICID = "max_upscale_percentage"
	GetMetricTimeseriesDataParamMETRICIDPageLoadTime GetMetricTimeseriesDataParamMETRICID = "page_load_time"
	GetMetricTimeseriesDataParamMETRICIDPlaybackFailurePercentage GetMetricTimeseriesDataParamMETRICID = "playback_failure_percentage"
	GetMetricTimeseriesDataParamMETRICIDPlaybackSuccessScore GetMetricTimeseriesDataParamMETRICID = "playback_success_score"
	GetMetricTimeseriesDataParamMETRICIDPlayerStartupTime GetMetricTimeseriesDataParamMETRICID = "player_startup_time"
	GetMetricTimeseriesDataParamMETRICIDPlayingTime GetMetricTimeseriesDataParamMETRICID = "playing_time"
	GetMetricTimeseriesDataParamMETRICIDRebufferCount GetMetricTimeseriesDataParamMETRICID = "rebuffer_count"
	GetMetricTimeseriesDataParamMETRICIDRebufferDuration GetMetricTimeseriesDataParamMETRICID = "rebuffer_duration"
	GetMetricTimeseriesDataParamMETRICIDRebufferFrequency GetMetricTimeseriesDataParamMETRICID = "rebuffer_frequency"
	GetMetricTimeseriesDataParamMETRICIDRebufferPercentage GetMetricTimeseriesDataParamMETRICID = "rebuffer_percentage"
	GetMetricTimeseriesDataParamMETRICIDRequestLatency GetMetricTimeseriesDataParamMETRICID = "request_latency"
	GetMetricTimeseriesDataParamMETRICIDRequestThroughput GetMetricTimeseriesDataParamMETRICID = "request_throughput"
	GetMetricTimeseriesDataParamMETRICIDRebufferScore GetMetricTimeseriesDataParamMETRICID = "rebuffer_score"
	GetMetricTimeseriesDataParamMETRICIDRequestsForFirstPreroll GetMetricTimeseriesDataParamMETRICID = "requests_for_first_preroll"
	GetMetricTimeseriesDataParamMETRICIDSeekLatency GetMetricTimeseriesDataParamMETRICID = "seek_latency"
	GetMetricTimeseriesDataParamMETRICIDStartupTimeScore GetMetricTimeseriesDataParamMETRICID = "startup_time_score"
	GetMetricTimeseriesDataParamMETRICIDUniqueViewers GetMetricTimeseriesDataParamMETRICID = "unique_viewers"
	GetMetricTimeseriesDataParamMETRICIDUpscalePercentage GetMetricTimeseriesDataParamMETRICID = "upscale_percentage"
	GetMetricTimeseriesDataParamMETRICIDVideoQualityScore GetMetricTimeseriesDataParamMETRICID = "video_quality_score"
	GetMetricTimeseriesDataParamMETRICIDVideoStartupPrerollLoadTime GetMetricTimeseriesDataParamMETRICID = "video_startup_preroll_load_time"
	GetMetricTimeseriesDataParamMETRICIDVideoStartupPrerollRequestTime GetMetricTimeseriesDataParamMETRICID = "video_startup_preroll_request_time"
	GetMetricTimeseriesDataParamMETRICIDVideoStartupTime GetMetricTimeseriesDataParamMETRICID = "video_startup_time"
	GetMetricTimeseriesDataParamMETRICIDViewerExperienceScore GetMetricTimeseriesDataParamMETRICID = "viewer_experience_score"
	GetMetricTimeseriesDataParamMETRICIDViews GetMetricTimeseriesDataParamMETRICID = "views"
	GetMetricTimeseriesDataParamMETRICIDWeightedAverageBitrate GetMetricTimeseriesDataParamMETRICID = "weighted_average_bitrate"
	GetMetricTimeseriesDataParamMETRICIDVideoStartupFailurePercentage GetMetricTimeseriesDataParamMETRICID = "video_startup_failure_percentage"
	GetMetricTimeseriesDataParamMETRICIDAdAttemptCount GetMetricTimeseriesDataParamMETRICID = "ad_attempt_count"
	GetMetricTimeseriesDataParamMETRICIDAdBreakCount GetMetricTimeseriesDataParamMETRICID = "ad_break_count"
	GetMetricTimeseriesDataParamMETRICIDAdBreakErrorCount GetMetricTimeseriesDataParamMETRICID = "ad_break_error_count"
	GetMetricTimeseriesDataParamMETRICIDAdBreakErrorPercentage GetMetricTimeseriesDataParamMETRICID = "ad_break_error_percentage"
	GetMetricTimeseriesDataParamMETRICIDAdErrorCount GetMetricTimeseriesDataParamMETRICID = "ad_error_count"
	GetMetricTimeseriesDataParamMETRICIDAdErrorPercentage GetMetricTimeseriesDataParamMETRICID = "ad_error_percentage"
	GetMetricTimeseriesDataParamMETRICIDAdExitBeforeStartCount GetMetricTimeseriesDataParamMETRICID = "ad_exit_before_start_count"
	GetMetricTimeseriesDataParamMETRICIDAdExitBeforeStartPercentage GetMetricTimeseriesDataParamMETRICID = "ad_exit_before_start_percentage"
	GetMetricTimeseriesDataParamMETRICIDAdImpressionCount GetMetricTimeseriesDataParamMETRICID = "ad_impression_count"
	GetMetricTimeseriesDataParamMETRICIDAdStartupErrorCount GetMetricTimeseriesDataParamMETRICID = "ad_startup_error_count"
	GetMetricTimeseriesDataParamMETRICIDAdStartupErrorPercentage GetMetricTimeseriesDataParamMETRICID = "ad_startup_error_percentage"
	GetMetricTimeseriesDataParamMETRICIDPlaybackBusinessExceptionPercentage GetMetricTimeseriesDataParamMETRICID = "playback_business_exception_percentage"
	GetMetricTimeseriesDataParamMETRICIDVideoStartupBusinessExceptionPercentage GetMetricTimeseriesDataParamMETRICID = "video_startup_business_exception_percentage"
	GetMetricTimeseriesDataParamMETRICIDViewContentStartupTime GetMetricTimeseriesDataParamMETRICID = "view_content_startup_time"
	GetMetricTimeseriesDataParamMETRICIDAdPrerollStartupTime GetMetricTimeseriesDataParamMETRICID = "ad_preroll_startup_time"
	GetMetricTimeseriesDataParamMETRICIDViewDroppedPercentage GetMetricTimeseriesDataParamMETRICID = "view_dropped_percentage"
	GetMetricTimeseriesDataParamMETRICIDRenditionChangeCount GetMetricTimeseriesDataParamMETRICID = "rendition_change_count"
	GetMetricTimeseriesDataParamMETRICIDRenditionUpshiftCount GetMetricTimeseriesDataParamMETRICID = "rendition_upshift_count"
	GetMetricTimeseriesDataParamMETRICIDRenditionDownshiftCount GetMetricTimeseriesDataParamMETRICID = "rendition_downshift_count"
)

type GetMetricTimeseriesDataParamMeasurement string

const (
	GetMetricTimeseriesDataParamMeasurement_95th GetMetricTimeseriesDataParamMeasurement = "95th"
	GetMetricTimeseriesDataParamMeasurementMedian GetMetricTimeseriesDataParamMeasurement = "median"
	GetMetricTimeseriesDataParamMeasurementAvg GetMetricTimeseriesDataParamMeasurement = "avg"
	GetMetricTimeseriesDataParamMeasurementCount GetMetricTimeseriesDataParamMeasurement = "count"
	GetMetricTimeseriesDataParamMeasurementSum GetMetricTimeseriesDataParamMeasurement = "sum"
)

type GetMetricTimeseriesDataParamOrderDirection string

const (
	GetMetricTimeseriesDataParamOrderDirectionAsc GetMetricTimeseriesDataParamOrderDirection = "asc"
	GetMetricTimeseriesDataParamOrderDirectionDesc GetMetricTimeseriesDataParamOrderDirection = "desc"
)

type GetMetricTimeseriesDataParamGroupBy string

const (
	GetMetricTimeseriesDataParamGroupByMinute GetMetricTimeseriesDataParamGroupBy = "minute"
	GetMetricTimeseriesDataParamGroupByTenMinutes GetMetricTimeseriesDataParamGroupBy = "ten_minutes"
	GetMetricTimeseriesDataParamGroupByHour GetMetricTimeseriesDataParamGroupBy = "hour"
	GetMetricTimeseriesDataParamGroupByDay GetMetricTimeseriesDataParamGroupBy = "day"
)

type ListAllMetricValuesParamDimension string

const (
	ListAllMetricValuesParamDimensionAsn ListAllMetricValuesParamDimension = "asn"
	ListAllMetricValuesParamDimensionAssetId ListAllMetricValuesParamDimension = "asset_id"
	ListAllMetricValuesParamDimensionBrowser ListAllMetricValuesParamDimension = "browser"
	ListAllMetricValuesParamDimensionBrowserVersion ListAllMetricValuesParamDimension = "browser_version"
	ListAllMetricValuesParamDimensionCdn ListAllMetricValuesParamDimension = "cdn"
	ListAllMetricValuesParamDimensionContinentCode ListAllMetricValuesParamDimension = "continent_code"
	ListAllMetricValuesParamDimensionCountry ListAllMetricValuesParamDimension = "country"
	ListAllMetricValuesParamDimensionCustom1 ListAllMetricValuesParamDimension = "custom_1"
	ListAllMetricValuesParamDimensionCustom2 ListAllMetricValuesParamDimension = "custom_2"
	ListAllMetricValuesParamDimensionCustom3 ListAllMetricValuesParamDimension = "custom_3"
	ListAllMetricValuesParamDimensionCustom4 ListAllMetricValuesParamDimension = "custom_4"
	ListAllMetricValuesParamDimensionCustom5 ListAllMetricValuesParamDimension = "custom_5"
	ListAllMetricValuesParamDimensionCustom6 ListAllMetricValuesParamDimension = "custom_6"
	ListAllMetricValuesParamDimensionCustom7 ListAllMetricValuesParamDimension = "custom_7"
	ListAllMetricValuesParamDimensionCustom8 ListAllMetricValuesParamDimension = "custom_8"
	ListAllMetricValuesParamDimensionCustom9 ListAllMetricValuesParamDimension = "custom_9"
	ListAllMetricValuesParamDimensionCustom10 ListAllMetricValuesParamDimension = "custom_10"
	ListAllMetricValuesParamDimensionExitBeforeVideoStart ListAllMetricValuesParamDimension = "exit_before_video_start"
	ListAllMetricValuesParamDimensionExperimentName ListAllMetricValuesParamDimension = "experiment_name"
	ListAllMetricValuesParamDimensionLiveStreamId ListAllMetricValuesParamDimension = "live_stream_id"
	ListAllMetricValuesParamDimensionOperatingSystem ListAllMetricValuesParamDimension = "operating_system"
	ListAllMetricValuesParamDimensionOperatingSystemVersion ListAllMetricValuesParamDimension = "operating_system_version"
	ListAllMetricValuesParamDimensionPageType ListAllMetricValuesParamDimension = "page_type"
	ListAllMetricValuesParamDimensionPageUrl ListAllMetricValuesParamDimension = "page_url"
	ListAllMetricValuesParamDimensionPlaybackFailure ListAllMetricValuesParamDimension = "playback_failure"
	ListAllMetricValuesParamDimensionPlaybackBusinessException ListAllMetricValuesParamDimension = "playback_business_exception"
	ListAllMetricValuesParamDimensionPlaybackId ListAllMetricValuesParamDimension = "playback_id"
	ListAllMetricValuesParamDimensionPlayerAutoplay ListAllMetricValuesParamDimension = "player_autoplay"
	ListAllMetricValuesParamDimensionPlayerErrorCode ListAllMetricValuesParamDimension = "player_error_code"
	ListAllMetricValuesParamDimensionPlayerMuxPluginName ListAllMetricValuesParamDimension = "player_mux_plugin_name"
	ListAllMetricValuesParamDimensionPlayerMuxPluginVersion ListAllMetricValuesParamDimension = "player_mux_plugin_version"
	ListAllMetricValuesParamDimensionPlayerName ListAllMetricValuesParamDimension = "player_name"
	ListAllMetricValuesParamDimensionPlayerPreload ListAllMetricValuesParamDimension = "player_preload"
	ListAllMetricValuesParamDimensionPlayerRemotePlayed ListAllMetricValuesParamDimension = "player_remote_played"
	ListAllMetricValuesParamDimensionPlayerSoftware ListAllMetricValuesParamDimension = "player_software"
	ListAllMetricValuesParamDimensionPlayerSoftwareVersion ListAllMetricValuesParamDimension = "player_software_version"
	ListAllMetricValuesParamDimensionPlayerVersion ListAllMetricValuesParamDimension = "player_version"
	ListAllMetricValuesParamDimensionPrerollAdAssetHostname ListAllMetricValuesParamDimension = "preroll_ad_asset_hostname"
	ListAllMetricValuesParamDimensionPrerollAdTagHostname ListAllMetricValuesParamDimension = "preroll_ad_tag_hostname"
	ListAllMetricValuesParamDimensionPrerollPlayed ListAllMetricValuesParamDimension = "preroll_played"
	ListAllMetricValuesParamDimensionPrerollRequested ListAllMetricValuesParamDimension = "preroll_requested"
	ListAllMetricValuesParamDimensionRegion ListAllMetricValuesParamDimension = "region"
	ListAllMetricValuesParamDimensionSourceHostname ListAllMetricValuesParamDimension = "source_hostname"
	ListAllMetricValuesParamDimensionSourceType ListAllMetricValuesParamDimension = "source_type"
	ListAllMetricValuesParamDimensionStreamType ListAllMetricValuesParamDimension = "stream_type"
	ListAllMetricValuesParamDimensionSubPropertyId ListAllMetricValuesParamDimension = "sub_property_id"
	ListAllMetricValuesParamDimensionVideoContentType ListAllMetricValuesParamDimension = "video_content_type"
	ListAllMetricValuesParamDimensionVideoEncodingVariant ListAllMetricValuesParamDimension = "video_encoding_variant"
	ListAllMetricValuesParamDimensionVideoId ListAllMetricValuesParamDimension = "video_id"
	ListAllMetricValuesParamDimensionVideoSeries ListAllMetricValuesParamDimension = "video_series"
	ListAllMetricValuesParamDimensionVideoStartupFailure ListAllMetricValuesParamDimension = "video_startup_failure"
	ListAllMetricValuesParamDimensionVideoStartupBusinessException ListAllMetricValuesParamDimension = "video_startup_business_exception"
	ListAllMetricValuesParamDimensionVideoTitle ListAllMetricValuesParamDimension = "video_title"
	ListAllMetricValuesParamDimensionViewDrmType ListAllMetricValuesParamDimension = "view_drm_type"
	ListAllMetricValuesParamDimensionViewHasAd ListAllMetricValuesParamDimension = "view_has_ad"
	ListAllMetricValuesParamDimensionViewSessionId ListAllMetricValuesParamDimension = "view_session_id"
	ListAllMetricValuesParamDimensionViewerConnectionType ListAllMetricValuesParamDimension = "viewer_connection_type"
	ListAllMetricValuesParamDimensionViewerDeviceCategory ListAllMetricValuesParamDimension = "viewer_device_category"
	ListAllMetricValuesParamDimensionViewerDeviceManufacturer ListAllMetricValuesParamDimension = "viewer_device_manufacturer"
	ListAllMetricValuesParamDimensionViewerDeviceModel ListAllMetricValuesParamDimension = "viewer_device_model"
	ListAllMetricValuesParamDimensionViewerDeviceName ListAllMetricValuesParamDimension = "viewer_device_name"
	ListAllMetricValuesParamDimensionViewerUserId ListAllMetricValuesParamDimension = "viewer_user_id"
	ListAllMetricValuesParamDimensionAdPlaybackFailure ListAllMetricValuesParamDimension = "ad_playback_failure"
	ListAllMetricValuesParamDimensionContentPlaybackFailure ListAllMetricValuesParamDimension = "content_playback_failure"
	ListAllMetricValuesParamDimensionViewDropped ListAllMetricValuesParamDimension = "view_dropped"
	ListAllMetricValuesParamDimensionClientApplicationName ListAllMetricValuesParamDimension = "client_application_name"
	ListAllMetricValuesParamDimensionClientApplicationVersion ListAllMetricValuesParamDimension = "client_application_version"
	ListAllMetricValuesParamDimensionVideoAffiliate ListAllMetricValuesParamDimension = "video_affiliate"
	ListAllMetricValuesParamDimensionViewerPlan ListAllMetricValuesParamDimension = "viewer_plan"
	ListAllMetricValuesParamDimensionViewerPlanStatus ListAllMetricValuesParamDimension = "viewer_plan_status"
	ListAllMetricValuesParamDimensionViewerPlanCategory ListAllMetricValuesParamDimension = "viewer_plan_category"
	ListAllMetricValuesParamDimensionViewDrmLevel ListAllMetricValuesParamDimension = "view_drm_level"
	ListAllMetricValuesParamDimensionVideoBrand ListAllMetricValuesParamDimension = "video_brand"
	ListAllMetricValuesParamDimensionUsedPip ListAllMetricValuesParamDimension = "used_pip"
	ListAllMetricValuesParamDimensionTimeShiftEnabled ListAllMetricValuesParamDimension = "time_shift_enabled"
	ListAllMetricValuesParamDimensionUsedCaptions ListAllMetricValuesParamDimension = "used_captions"
	ListAllMetricValuesParamDimensionVideoCodec ListAllMetricValuesParamDimension = "video_codec"
	ListAllMetricValuesParamDimensionAudioCodec ListAllMetricValuesParamDimension = "audio_codec"
	ListAllMetricValuesParamDimensionVideoDynamicRangeType ListAllMetricValuesParamDimension = "video_dynamic_range_type"
	ListAllMetricValuesParamDimensionViewCdnEdgePop ListAllMetricValuesParamDimension = "view_cdn_edge_pop"
	ListAllMetricValuesParamDimensionViewCdnOrigin ListAllMetricValuesParamDimension = "view_cdn_origin"
	ListAllMetricValuesParamDimensionVideoCreatorId ListAllMetricValuesParamDimension = "video_creator_id"
	ListAllMetricValuesParamDimensionVideoCdnTrace ListAllMetricValuesParamDimension = "video_cdn_trace"
)

type GetEngagementHotspotsAssetParamOrderDirection string

const (
	GetEngagementHotspotsAssetParamOrderDirectionAsc GetEngagementHotspotsAssetParamOrderDirection = "asc"
	GetEngagementHotspotsAssetParamOrderDirectionDesc GetEngagementHotspotsAssetParamOrderDirection = "desc"
)

type GetEngagementHotspotsVideoParamOrderDirection string

const (
	GetEngagementHotspotsVideoParamOrderDirectionAsc GetEngagementHotspotsVideoParamOrderDirection = "asc"
	GetEngagementHotspotsVideoParamOrderDirectionDesc GetEngagementHotspotsVideoParamOrderDirection = "desc"
)

type GetEngagementHotspotsPlaybackIdParamOrderDirection string

const (
	GetEngagementHotspotsPlaybackIdParamOrderDirectionAsc GetEngagementHotspotsPlaybackIdParamOrderDirection = "asc"
	GetEngagementHotspotsPlaybackIdParamOrderDirectionDesc GetEngagementHotspotsPlaybackIdParamOrderDirection = "desc"
)

type GetMonitoringBreakdownParamMONITORINGMETRICID string

const (
	GetMonitoringBreakdownParamMONITORINGMETRICIDCurrentConcurrentViewers GetMonitoringBreakdownParamMONITORINGMETRICID = "current-concurrent-viewers"
	GetMonitoringBreakdownParamMONITORINGMETRICIDCurrentRebufferingPercentage GetMonitoringBreakdownParamMONITORINGMETRICID = "current-rebuffering-percentage"
	GetMonitoringBreakdownParamMONITORINGMETRICIDExitsBeforeVideoStart GetMonitoringBreakdownParamMONITORINGMETRICID = "exits-before-video-start"
	GetMonitoringBreakdownParamMONITORINGMETRICIDPlaybackFailurePercentage GetMonitoringBreakdownParamMONITORINGMETRICID = "playback-failure-percentage"
	GetMonitoringBreakdownParamMONITORINGMETRICIDCurrentAverageBitrate GetMonitoringBreakdownParamMONITORINGMETRICID = "current-average-bitrate"
	GetMonitoringBreakdownParamMONITORINGMETRICIDVideoStartupFailurePercentage GetMonitoringBreakdownParamMONITORINGMETRICID = "video-startup-failure-percentage"
)

type GetMonitoringBreakdownParamDimension string

const (
	GetMonitoringBreakdownParamDimensionAsn GetMonitoringBreakdownParamDimension = "asn"
	GetMonitoringBreakdownParamDimensionCdn GetMonitoringBreakdownParamDimension = "cdn"
	GetMonitoringBreakdownParamDimensionCountry GetMonitoringBreakdownParamDimension = "country"
	GetMonitoringBreakdownParamDimensionOperatingSystem GetMonitoringBreakdownParamDimension = "operating_system"
	GetMonitoringBreakdownParamDimensionPlayerName GetMonitoringBreakdownParamDimension = "player_name"
	GetMonitoringBreakdownParamDimensionRegion GetMonitoringBreakdownParamDimension = "region"
	GetMonitoringBreakdownParamDimensionStreamType GetMonitoringBreakdownParamDimension = "stream_type"
	GetMonitoringBreakdownParamDimensionSubPropertyId GetMonitoringBreakdownParamDimension = "sub_property_id"
	GetMonitoringBreakdownParamDimensionVideoSeries GetMonitoringBreakdownParamDimension = "video_series"
	GetMonitoringBreakdownParamDimensionVideoTitle GetMonitoringBreakdownParamDimension = "video_title"
	GetMonitoringBreakdownParamDimensionViewHasAd GetMonitoringBreakdownParamDimension = "view_has_ad"
)

type GetMonitoringBreakdownParamOrderBy string

const (
	GetMonitoringBreakdownParamOrderByNegativeImpact GetMonitoringBreakdownParamOrderBy = "negative_impact"
	GetMonitoringBreakdownParamOrderByValue GetMonitoringBreakdownParamOrderBy = "value"
	GetMonitoringBreakdownParamOrderByViews GetMonitoringBreakdownParamOrderBy = "views"
	GetMonitoringBreakdownParamOrderByField GetMonitoringBreakdownParamOrderBy = "field"
)

type GetMonitoringBreakdownParamOrderDirection string

const (
	GetMonitoringBreakdownParamOrderDirectionAsc GetMonitoringBreakdownParamOrderDirection = "asc"
	GetMonitoringBreakdownParamOrderDirectionDesc GetMonitoringBreakdownParamOrderDirection = "desc"
)

type GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID string

const (
	GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICIDCurrentConcurrentViewers GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID = "current-concurrent-viewers"
	GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICIDCurrentRebufferingPercentage GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID = "current-rebuffering-percentage"
	GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICIDExitsBeforeVideoStart GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID = "exits-before-video-start"
	GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICIDPlaybackFailurePercentage GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID = "playback-failure-percentage"
	GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICIDCurrentAverageBitrate GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID = "current-average-bitrate"
	GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICIDVideoStartupFailurePercentage GetMonitoringBreakdownTimeseriesParamMONITORINGMETRICID = "video-startup-failure-percentage"
)

type GetMonitoringBreakdownTimeseriesParamDimension string

const (
	GetMonitoringBreakdownTimeseriesParamDimensionAsn GetMonitoringBreakdownTimeseriesParamDimension = "asn"
	GetMonitoringBreakdownTimeseriesParamDimensionCdn GetMonitoringBreakdownTimeseriesParamDimension = "cdn"
	GetMonitoringBreakdownTimeseriesParamDimensionCountry GetMonitoringBreakdownTimeseriesParamDimension = "country"
	GetMonitoringBreakdownTimeseriesParamDimensionOperatingSystem GetMonitoringBreakdownTimeseriesParamDimension = "operating_system"
	GetMonitoringBreakdownTimeseriesParamDimensionPlayerName GetMonitoringBreakdownTimeseriesParamDimension = "player_name"
	GetMonitoringBreakdownTimeseriesParamDimensionRegion GetMonitoringBreakdownTimeseriesParamDimension = "region"
	GetMonitoringBreakdownTimeseriesParamDimensionStreamType GetMonitoringBreakdownTimeseriesParamDimension = "stream_type"
	GetMonitoringBreakdownTimeseriesParamDimensionSubPropertyId GetMonitoringBreakdownTimeseriesParamDimension = "sub_property_id"
	GetMonitoringBreakdownTimeseriesParamDimensionVideoSeries GetMonitoringBreakdownTimeseriesParamDimension = "video_series"
	GetMonitoringBreakdownTimeseriesParamDimensionVideoTitle GetMonitoringBreakdownTimeseriesParamDimension = "video_title"
	GetMonitoringBreakdownTimeseriesParamDimensionViewHasAd GetMonitoringBreakdownTimeseriesParamDimension = "view_has_ad"
)

type GetMonitoringBreakdownTimeseriesParamOrderBy string

const (
	GetMonitoringBreakdownTimeseriesParamOrderByNegativeImpact GetMonitoringBreakdownTimeseriesParamOrderBy = "negative_impact"
	GetMonitoringBreakdownTimeseriesParamOrderByValue GetMonitoringBreakdownTimeseriesParamOrderBy = "value"
	GetMonitoringBreakdownTimeseriesParamOrderByViews GetMonitoringBreakdownTimeseriesParamOrderBy = "views"
	GetMonitoringBreakdownTimeseriesParamOrderByField GetMonitoringBreakdownTimeseriesParamOrderBy = "field"
)

type GetMonitoringBreakdownTimeseriesParamOrderDirection string

const (
	GetMonitoringBreakdownTimeseriesParamOrderDirectionAsc GetMonitoringBreakdownTimeseriesParamOrderDirection = "asc"
	GetMonitoringBreakdownTimeseriesParamOrderDirectionDesc GetMonitoringBreakdownTimeseriesParamOrderDirection = "desc"
)

type GetMonitoringHistogramTimeseriesParamMONITORINGHISTOGRAMMETRICID string

const (
	GetMonitoringHistogramTimeseriesParamMONITORINGHISTOGRAMMETRICIDVideoStartupTime GetMonitoringHistogramTimeseriesParamMONITORINGHISTOGRAMMETRICID = "video-startup-time"
)

type GetMonitoringTimeseriesParamMONITORINGMETRICID string

const (
	GetMonitoringTimeseriesParamMONITORINGMETRICIDCurrentConcurrentViewers GetMonitoringTimeseriesParamMONITORINGMETRICID = "current-concurrent-viewers"
	GetMonitoringTimeseriesParamMONITORINGMETRICIDCurrentRebufferingPercentage GetMonitoringTimeseriesParamMONITORINGMETRICID = "current-rebuffering-percentage"
	GetMonitoringTimeseriesParamMONITORINGMETRICIDExitsBeforeVideoStart GetMonitoringTimeseriesParamMONITORINGMETRICID = "exits-before-video-start"
	GetMonitoringTimeseriesParamMONITORINGMETRICIDPlaybackFailurePercentage GetMonitoringTimeseriesParamMONITORINGMETRICID = "playback-failure-percentage"
	GetMonitoringTimeseriesParamMONITORINGMETRICIDCurrentAverageBitrate GetMonitoringTimeseriesParamMONITORINGMETRICID = "current-average-bitrate"
	GetMonitoringTimeseriesParamMONITORINGMETRICIDVideoStartupFailurePercentage GetMonitoringTimeseriesParamMONITORINGMETRICID = "video-startup-failure-percentage"
)

type GetRealtimeBreakdownParamREALTIMEMETRICID string

const (
	GetRealtimeBreakdownParamREALTIMEMETRICIDCurrentConcurrentViewers GetRealtimeBreakdownParamREALTIMEMETRICID = "current-concurrent-viewers"
	GetRealtimeBreakdownParamREALTIMEMETRICIDCurrentRebufferingPercentage GetRealtimeBreakdownParamREALTIMEMETRICID = "current-rebuffering-percentage"
	GetRealtimeBreakdownParamREALTIMEMETRICIDExitsBeforeVideoStart GetRealtimeBreakdownParamREALTIMEMETRICID = "exits-before-video-start"
	GetRealtimeBreakdownParamREALTIMEMETRICIDPlaybackFailurePercentage GetRealtimeBreakdownParamREALTIMEMETRICID = "playback-failure-percentage"
	GetRealtimeBreakdownParamREALTIMEMETRICIDCurrentAverageBitrate GetRealtimeBreakdownParamREALTIMEMETRICID = "current-average-bitrate"
)

type GetRealtimeBreakdownParamDimension string

const (
	GetRealtimeBreakdownParamDimensionAsn GetRealtimeBreakdownParamDimension = "asn"
	GetRealtimeBreakdownParamDimensionCdn GetRealtimeBreakdownParamDimension = "cdn"
	GetRealtimeBreakdownParamDimensionCountry GetRealtimeBreakdownParamDimension = "country"
	GetRealtimeBreakdownParamDimensionOperatingSystem GetRealtimeBreakdownParamDimension = "operating_system"
	GetRealtimeBreakdownParamDimensionPlayerName GetRealtimeBreakdownParamDimension = "player_name"
	GetRealtimeBreakdownParamDimensionRegion GetRealtimeBreakdownParamDimension = "region"
	GetRealtimeBreakdownParamDimensionStreamType GetRealtimeBreakdownParamDimension = "stream_type"
	GetRealtimeBreakdownParamDimensionSubPropertyId GetRealtimeBreakdownParamDimension = "sub_property_id"
	GetRealtimeBreakdownParamDimensionVideoSeries GetRealtimeBreakdownParamDimension = "video_series"
	GetRealtimeBreakdownParamDimensionVideoTitle GetRealtimeBreakdownParamDimension = "video_title"
)

type GetRealtimeBreakdownParamOrderBy string

const (
	GetRealtimeBreakdownParamOrderByNegativeImpact GetRealtimeBreakdownParamOrderBy = "negative_impact"
	GetRealtimeBreakdownParamOrderByValue GetRealtimeBreakdownParamOrderBy = "value"
	GetRealtimeBreakdownParamOrderByViews GetRealtimeBreakdownParamOrderBy = "views"
	GetRealtimeBreakdownParamOrderByField GetRealtimeBreakdownParamOrderBy = "field"
)

type GetRealtimeBreakdownParamOrderDirection string

const (
	GetRealtimeBreakdownParamOrderDirectionAsc GetRealtimeBreakdownParamOrderDirection = "asc"
	GetRealtimeBreakdownParamOrderDirectionDesc GetRealtimeBreakdownParamOrderDirection = "desc"
)

type GetRealtimeHistogramTimeseriesParamREALTIMEHISTOGRAMMETRICID string

const (
	GetRealtimeHistogramTimeseriesParamREALTIMEHISTOGRAMMETRICIDVideoStartupTime GetRealtimeHistogramTimeseriesParamREALTIMEHISTOGRAMMETRICID = "video-startup-time"
)

type GetRealtimeTimeseriesParamREALTIMEMETRICID string

const (
	GetRealtimeTimeseriesParamREALTIMEMETRICIDCurrentConcurrentViewers GetRealtimeTimeseriesParamREALTIMEMETRICID = "current-concurrent-viewers"
	GetRealtimeTimeseriesParamREALTIMEMETRICIDCurrentRebufferingPercentage GetRealtimeTimeseriesParamREALTIMEMETRICID = "current-rebuffering-percentage"
	GetRealtimeTimeseriesParamREALTIMEMETRICIDExitsBeforeVideoStart GetRealtimeTimeseriesParamREALTIMEMETRICID = "exits-before-video-start"
	GetRealtimeTimeseriesParamREALTIMEMETRICIDPlaybackFailurePercentage GetRealtimeTimeseriesParamREALTIMEMETRICID = "playback-failure-percentage"
	GetRealtimeTimeseriesParamREALTIMEMETRICIDCurrentAverageBitrate GetRealtimeTimeseriesParamREALTIMEMETRICID = "current-average-bitrate"
)

type ListIncidentsParamOrderBy string

const (
	ListIncidentsParamOrderByNegativeImpact ListIncidentsParamOrderBy = "negative_impact"
	ListIncidentsParamOrderByValue ListIncidentsParamOrderBy = "value"
	ListIncidentsParamOrderByViews ListIncidentsParamOrderBy = "views"
	ListIncidentsParamOrderByField ListIncidentsParamOrderBy = "field"
)

type ListIncidentsParamOrderDirection string

const (
	ListIncidentsParamOrderDirectionAsc ListIncidentsParamOrderDirection = "asc"
	ListIncidentsParamOrderDirectionDesc ListIncidentsParamOrderDirection = "desc"
)

type ListIncidentsParamStatus string

const (
	ListIncidentsParamStatusOpen ListIncidentsParamStatus = "open"
	ListIncidentsParamStatusClosed ListIncidentsParamStatus = "closed"
	ListIncidentsParamStatusExpired ListIncidentsParamStatus = "expired"
)

type ListIncidentsParamSeverity string

const (
	ListIncidentsParamSeverityWarning ListIncidentsParamSeverity = "warning"
	ListIncidentsParamSeverityAlert ListIncidentsParamSeverity = "alert"
)

type ListRelatedIncidentsParamOrderBy string

const (
	ListRelatedIncidentsParamOrderByNegativeImpact ListRelatedIncidentsParamOrderBy = "negative_impact"
	ListRelatedIncidentsParamOrderByValue ListRelatedIncidentsParamOrderBy = "value"
	ListRelatedIncidentsParamOrderByViews ListRelatedIncidentsParamOrderBy = "views"
	ListRelatedIncidentsParamOrderByField ListRelatedIncidentsParamOrderBy = "field"
)

type ListRelatedIncidentsParamOrderDirection string

const (
	ListRelatedIncidentsParamOrderDirectionAsc ListRelatedIncidentsParamOrderDirection = "asc"
	ListRelatedIncidentsParamOrderDirectionDesc ListRelatedIncidentsParamOrderDirection = "desc"
)

type ListAnnotationsParamOrderDirection string

const (
	ListAnnotationsParamOrderDirectionAsc ListAnnotationsParamOrderDirection = "asc"
	ListAnnotationsParamOrderDirectionDesc ListAnnotationsParamOrderDirection = "desc"
)

type ListJobsParamWorkflow string

const (
	ListJobsParamWorkflowSummarize ListJobsParamWorkflow = "summarize"
	ListJobsParamWorkflowModerate ListJobsParamWorkflow = "moderate"
	ListJobsParamWorkflowGenerateChapters ListJobsParamWorkflow = "generate-chapters"
	ListJobsParamWorkflowFindScenes ListJobsParamWorkflow = "find-scenes"
	ListJobsParamWorkflowEditCaptions ListJobsParamWorkflow = "edit-captions"
	ListJobsParamWorkflowTranslateCaptions ListJobsParamWorkflow = "translate-captions"
	ListJobsParamWorkflowTranslateAudio ListJobsParamWorkflow = "translate-audio"
	ListJobsParamWorkflowAskQuestions ListJobsParamWorkflow = "ask-questions"
	ListJobsParamWorkflowFindKeyMoments ListJobsParamWorkflow = "find-key-moments"
	ListJobsParamWorkflowGenerateEngagementInsights ListJobsParamWorkflow = "generate-engagement-insights"
	ListJobsParamWorkflowGeneratePremiumCaptions ListJobsParamWorkflow = "generate-premium-captions"
	ListJobsParamWorkflowFindBestThumbnails ListJobsParamWorkflow = "find-best-thumbnails"
)

type GetThumbnailParamEXTENSION string

const (
	GetThumbnailParamEXTENSIONJpg GetThumbnailParamEXTENSION = "jpg"
	GetThumbnailParamEXTENSIONPng GetThumbnailParamEXTENSION = "png"
	GetThumbnailParamEXTENSIONWebp GetThumbnailParamEXTENSION = "webp"
)

type GetThumbnailParamRotate int

const (
	GetThumbnailParamRotate90 GetThumbnailParamRotate = 90
	GetThumbnailParamRotate180 GetThumbnailParamRotate = 180
	GetThumbnailParamRotate270 GetThumbnailParamRotate = 270
)

type GetThumbnailParamFitMode string

const (
	GetThumbnailParamFitModePreserve GetThumbnailParamFitMode = "preserve"
	GetThumbnailParamFitModeStretch GetThumbnailParamFitMode = "stretch"
	GetThumbnailParamFitModeCrop GetThumbnailParamFitMode = "crop"
	GetThumbnailParamFitModeSmartcrop GetThumbnailParamFitMode = "smartcrop"
	GetThumbnailParamFitModePad GetThumbnailParamFitMode = "pad"
)

type GetAnimatedParamEXTENSION string

const (
	GetAnimatedParamEXTENSIONGif GetAnimatedParamEXTENSION = "gif"
	GetAnimatedParamEXTENSIONWebp GetAnimatedParamEXTENSION = "webp"
)

type GetImageStoryboardParamEXTENSION string

const (
	GetImageStoryboardParamEXTENSIONJpg GetImageStoryboardParamEXTENSION = "jpg"
	GetImageStoryboardParamEXTENSIONPng GetImageStoryboardParamEXTENSION = "png"
	GetImageStoryboardParamEXTENSIONWebp GetImageStoryboardParamEXTENSION = "webp"
)

type GetJsonStoryboardParamFormat string

const (
	GetJsonStoryboardParamFormatJpg GetJsonStoryboardParamFormat = "jpg"
	GetJsonStoryboardParamFormatPng GetJsonStoryboardParamFormat = "png"
	GetJsonStoryboardParamFormatWebp GetJsonStoryboardParamFormat = "webp"
)

type GetHlsManifestParamMaxResolution string

const (
	GetHlsManifestParamMaxResolution_270p GetHlsManifestParamMaxResolution = "270p"
	GetHlsManifestParamMaxResolution_360p GetHlsManifestParamMaxResolution = "360p"
	GetHlsManifestParamMaxResolution_480p GetHlsManifestParamMaxResolution = "480p"
	GetHlsManifestParamMaxResolution_540p GetHlsManifestParamMaxResolution = "540p"
	GetHlsManifestParamMaxResolution_720p GetHlsManifestParamMaxResolution = "720p"
	GetHlsManifestParamMaxResolution_1080p GetHlsManifestParamMaxResolution = "1080p"
	GetHlsManifestParamMaxResolution_1440p GetHlsManifestParamMaxResolution = "1440p"
	GetHlsManifestParamMaxResolution_2160p GetHlsManifestParamMaxResolution = "2160p"
)

type GetHlsManifestParamMinResolution string

const (
	GetHlsManifestParamMinResolution_270p GetHlsManifestParamMinResolution = "270p"
	GetHlsManifestParamMinResolution_360p GetHlsManifestParamMinResolution = "360p"
	GetHlsManifestParamMinResolution_480p GetHlsManifestParamMinResolution = "480p"
	GetHlsManifestParamMinResolution_540p GetHlsManifestParamMinResolution = "540p"
	GetHlsManifestParamMinResolution_720p GetHlsManifestParamMinResolution = "720p"
	GetHlsManifestParamMinResolution_1080p GetHlsManifestParamMinResolution = "1080p"
	GetHlsManifestParamMinResolution_1440p GetHlsManifestParamMinResolution = "1440p"
	GetHlsManifestParamMinResolution_2160p GetHlsManifestParamMinResolution = "2160p"
)

type GetHlsManifestParamRenditionOrder string

const (
	GetHlsManifestParamRenditionOrderDesc GetHlsManifestParamRenditionOrder = "desc"
)

type GetStaticRenditionParamFILENAME string

const (
	GetStaticRenditionParamFILENAMECapped1080pMp4 GetStaticRenditionParamFILENAME = "capped-1080p.mp4"
	GetStaticRenditionParamFILENAMEAudioM4a GetStaticRenditionParamFILENAME = "audio.m4a"
	GetStaticRenditionParamFILENAMELowMp4 GetStaticRenditionParamFILENAME = "low.mp4"
	GetStaticRenditionParamFILENAMEMediumMp4 GetStaticRenditionParamFILENAME = "medium.mp4"
	GetStaticRenditionParamFILENAMEHighMp4 GetStaticRenditionParamFILENAME = "high.mp4"
)
