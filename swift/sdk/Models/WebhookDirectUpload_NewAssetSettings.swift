import Foundation

public struct WebhookDirectUpload_NewAssetSettings: Codable {
    public let inputs: [WebhookDirectUpload_NewAssetSettings_Inputs]?
    public let playbackPolicies: [WebhookDirectUpload_NewAssetSettings_PlaybackPolicies]?
    public let advancedPlaybackPolicies: [WebhookDirectUpload_NewAssetSettings_AdvancedPlaybackPolicies]?
    public let perTitleEncode: Bool?
    public let passthrough: String?
    public let mp4Support: WebhookDirectUpload_NewAssetSettings_Mp4Support?
    public let normalizeAudio: Bool?
    public let masterAccess: WebhookDirectUpload_NewAssetSettings_MasterAccess?
    public let test: Bool?
    public let maxResolutionTier: WebhookDirectUpload_NewAssetSettings_MaxResolutionTier?
    public let encodingTier: WebhookDirectUpload_NewAssetSettings_EncodingTier?
    public let videoQuality: WebhookDirectUpload_NewAssetSettings_VideoQuality?
    public let staticRenditions: [WebhookDirectUpload_NewAssetSettings_StaticRenditions]?
    public let meta: WebhookDirectUpload_NewAssetSettings_Meta?
    public let copyOverlays: Bool?

    public init(
        inputs: [WebhookDirectUpload_NewAssetSettings_Inputs]? = nil,
        playbackPolicies: [WebhookDirectUpload_NewAssetSettings_PlaybackPolicies]? = nil,
        advancedPlaybackPolicies: [WebhookDirectUpload_NewAssetSettings_AdvancedPlaybackPolicies]? = nil,
        perTitleEncode: Bool? = nil,
        passthrough: String? = nil,
        mp4Support: WebhookDirectUpload_NewAssetSettings_Mp4Support? = nil,
        normalizeAudio: Bool? = nil,
        masterAccess: WebhookDirectUpload_NewAssetSettings_MasterAccess? = nil,
        test: Bool? = nil,
        maxResolutionTier: WebhookDirectUpload_NewAssetSettings_MaxResolutionTier? = nil,
        encodingTier: WebhookDirectUpload_NewAssetSettings_EncodingTier? = nil,
        videoQuality: WebhookDirectUpload_NewAssetSettings_VideoQuality? = nil,
        staticRenditions: [WebhookDirectUpload_NewAssetSettings_StaticRenditions]? = nil,
        meta: WebhookDirectUpload_NewAssetSettings_Meta? = nil,
        copyOverlays: Bool? = nil
    ) {
        self.inputs = inputs
        self.playbackPolicies = playbackPolicies
        self.advancedPlaybackPolicies = advancedPlaybackPolicies
        self.perTitleEncode = perTitleEncode
        self.passthrough = passthrough
        self.mp4Support = mp4Support
        self.normalizeAudio = normalizeAudio
        self.masterAccess = masterAccess
        self.test = test
        self.maxResolutionTier = maxResolutionTier
        self.encodingTier = encodingTier
        self.videoQuality = videoQuality
        self.staticRenditions = staticRenditions
        self.meta = meta
        self.copyOverlays = copyOverlays
    }

    enum CodingKeys: String, CodingKey {
        case inputs
        case playbackPolicies = "playback_policies"
        case advancedPlaybackPolicies = "advanced_playback_policies"
        case perTitleEncode = "per_title_encode"
        case passthrough
        case mp4Support = "mp4_support"
        case normalizeAudio = "normalize_audio"
        case masterAccess = "master_access"
        case test
        case maxResolutionTier = "max_resolution_tier"
        case encodingTier = "encoding_tier"
        case videoQuality = "video_quality"
        case staticRenditions = "static_renditions"
        case meta
        case copyOverlays = "copy_overlays"
    }
}
