import Foundation

public struct AssetOptions: Codable {
    public let input: [InputSettings]?
    public let inputs: [InputSettings]?
    public let playbackPolicy: [PlaybackPolicy]?
    public let playbackPolicies: [PlaybackPolicy]?
    public let advancedPlaybackPolicies: [CreatePlaybackIDRequest]?
    public let passthrough: String?
    public let mp4Support: AssetOptions_Mp4Support?
    public let normalizeAudio: Bool?
    public let masterAccess: AssetOptions_MasterAccess?
    public let test: Bool?
    public let maxResolutionTier: AssetOptions_MaxResolutionTier?
    public let encodingTier: AssetOptions_EncodingTier?
    public let videoQuality: AssetOptions_VideoQuality?
    public let staticRenditions: [CreateStaticRenditionRequest]?
    public let meta: AssetMetadata?
    public let copyOverlays: Bool?
    public let directives: [AssetDirective]?
    public let generateShots: Bool?

    public init(
        input: [InputSettings]? = nil,
        inputs: [InputSettings]? = nil,
        playbackPolicy: [PlaybackPolicy]? = nil,
        playbackPolicies: [PlaybackPolicy]? = nil,
        advancedPlaybackPolicies: [CreatePlaybackIDRequest]? = nil,
        passthrough: String? = nil,
        mp4Support: AssetOptions_Mp4Support? = nil,
        normalizeAudio: Bool? = nil,
        masterAccess: AssetOptions_MasterAccess? = nil,
        test: Bool? = nil,
        maxResolutionTier: AssetOptions_MaxResolutionTier? = nil,
        encodingTier: AssetOptions_EncodingTier? = nil,
        videoQuality: AssetOptions_VideoQuality? = nil,
        staticRenditions: [CreateStaticRenditionRequest]? = nil,
        meta: AssetMetadata? = nil,
        copyOverlays: Bool? = nil,
        directives: [AssetDirective]? = nil,
        generateShots: Bool? = nil
    ) {
        self.input = input
        self.inputs = inputs
        self.playbackPolicy = playbackPolicy
        self.playbackPolicies = playbackPolicies
        self.advancedPlaybackPolicies = advancedPlaybackPolicies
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
        self.directives = directives
        self.generateShots = generateShots
    }

    enum CodingKeys: String, CodingKey {
        case input
        case inputs
        case playbackPolicy = "playback_policy"
        case playbackPolicies = "playback_policies"
        case advancedPlaybackPolicies = "advanced_playback_policies"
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
        case directives
        case generateShots = "generate_shots"
    }
}
