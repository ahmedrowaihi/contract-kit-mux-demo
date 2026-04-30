import Foundation

public struct CreateLiveStreamRequest: Codable {
    public let playbackPolicy: [PlaybackPolicy]?
    public let playbackPolicies: [PlaybackPolicy]?
    public let advancedPlaybackPolicies: [CreatePlaybackIDRequest]?
    public let newAssetSettings: AssetOptions?
    public let reconnectWindow: Float?
    public let useSlateForStandardLatency: Bool?
    public let reconnectSlateUrl: String?
    public let passthrough: String?
    public let audioOnly: Bool?
    public let embeddedSubtitles: [LiveStreamEmbeddedSubtitleRequest]?
    public let generatedSubtitles: [LiveStreamGeneratedSubtitleRequest]?
    public let reducedLatency: Bool?
    public let lowLatency: Bool?
    public let latencyMode: CreateLiveStreamRequest_LatencyMode?
    public let test: Bool?
    public let simulcastTargets: [CreateSimulcastTargetRequest]?
    public let maxContinuousDuration: MaxContinuousDuration?
    public let meta: LiveStreamMetadata?

    public init(
        playbackPolicy: [PlaybackPolicy]? = nil,
        playbackPolicies: [PlaybackPolicy]? = nil,
        advancedPlaybackPolicies: [CreatePlaybackIDRequest]? = nil,
        newAssetSettings: AssetOptions? = nil,
        reconnectWindow: Float? = nil,
        useSlateForStandardLatency: Bool? = nil,
        reconnectSlateUrl: String? = nil,
        passthrough: String? = nil,
        audioOnly: Bool? = nil,
        embeddedSubtitles: [LiveStreamEmbeddedSubtitleRequest]? = nil,
        generatedSubtitles: [LiveStreamGeneratedSubtitleRequest]? = nil,
        reducedLatency: Bool? = nil,
        lowLatency: Bool? = nil,
        latencyMode: CreateLiveStreamRequest_LatencyMode? = nil,
        test: Bool? = nil,
        simulcastTargets: [CreateSimulcastTargetRequest]? = nil,
        maxContinuousDuration: MaxContinuousDuration? = nil,
        meta: LiveStreamMetadata? = nil
    ) {
        self.playbackPolicy = playbackPolicy
        self.playbackPolicies = playbackPolicies
        self.advancedPlaybackPolicies = advancedPlaybackPolicies
        self.newAssetSettings = newAssetSettings
        self.reconnectWindow = reconnectWindow
        self.useSlateForStandardLatency = useSlateForStandardLatency
        self.reconnectSlateUrl = reconnectSlateUrl
        self.passthrough = passthrough
        self.audioOnly = audioOnly
        self.embeddedSubtitles = embeddedSubtitles
        self.generatedSubtitles = generatedSubtitles
        self.reducedLatency = reducedLatency
        self.lowLatency = lowLatency
        self.latencyMode = latencyMode
        self.test = test
        self.simulcastTargets = simulcastTargets
        self.maxContinuousDuration = maxContinuousDuration
        self.meta = meta
    }

    enum CodingKeys: String, CodingKey {
        case playbackPolicy = "playback_policy"
        case playbackPolicies = "playback_policies"
        case advancedPlaybackPolicies = "advanced_playback_policies"
        case newAssetSettings = "new_asset_settings"
        case reconnectWindow = "reconnect_window"
        case useSlateForStandardLatency = "use_slate_for_standard_latency"
        case reconnectSlateUrl = "reconnect_slate_url"
        case passthrough
        case audioOnly = "audio_only"
        case embeddedSubtitles = "embedded_subtitles"
        case generatedSubtitles = "generated_subtitles"
        case reducedLatency = "reduced_latency"
        case lowLatency = "low_latency"
        case latencyMode = "latency_mode"
        case test
        case simulcastTargets = "simulcast_targets"
        case maxContinuousDuration = "max_continuous_duration"
        case meta
    }
}
