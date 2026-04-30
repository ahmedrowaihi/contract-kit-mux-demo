import Foundation

public struct LiveStream: Codable {
    public let id: String
    public let createdAt: String
    public let streamKey: String
    public let activeAssetId: String?
    public let recentAssetIds: [String]?
    public let status: LiveStreamStatus
    public let playbackIds: [PlaybackID]?
    public let newAssetSettings: AssetOptions?
    public let passthrough: String?
    public let audioOnly: Bool?
    public let embeddedSubtitles: [LiveStreamEmbeddedSubtitleSettings]?
    public let generatedSubtitles: [LiveStreamGeneratedSubtitleSettings]?
    public let reconnectWindow: Float?
    public let useSlateForStandardLatency: Bool?
    public let reconnectSlateUrl: String?
    public let reducedLatency: Bool?
    public let lowLatency: Bool?
    public let simulcastTargets: [SimulcastTarget]?
    public let latencyMode: LiveStream_LatencyMode
    public let test: Bool?
    public let maxContinuousDuration: MaxContinuousDuration
    public let srtPassphrase: String?
    public let activeIngestProtocol: LiveStream_ActiveIngestProtocol?
    public let meta: LiveStreamMetadata?

    public init(
        id: String,
        createdAt: String,
        streamKey: String,
        activeAssetId: String? = nil,
        recentAssetIds: [String]? = nil,
        status: LiveStreamStatus,
        playbackIds: [PlaybackID]? = nil,
        newAssetSettings: AssetOptions? = nil,
        passthrough: String? = nil,
        audioOnly: Bool? = nil,
        embeddedSubtitles: [LiveStreamEmbeddedSubtitleSettings]? = nil,
        generatedSubtitles: [LiveStreamGeneratedSubtitleSettings]? = nil,
        reconnectWindow: Float? = nil,
        useSlateForStandardLatency: Bool? = nil,
        reconnectSlateUrl: String? = nil,
        reducedLatency: Bool? = nil,
        lowLatency: Bool? = nil,
        simulcastTargets: [SimulcastTarget]? = nil,
        latencyMode: LiveStream_LatencyMode,
        test: Bool? = nil,
        maxContinuousDuration: MaxContinuousDuration,
        srtPassphrase: String? = nil,
        activeIngestProtocol: LiveStream_ActiveIngestProtocol? = nil,
        meta: LiveStreamMetadata? = nil
    ) {
        self.id = id
        self.createdAt = createdAt
        self.streamKey = streamKey
        self.activeAssetId = activeAssetId
        self.recentAssetIds = recentAssetIds
        self.status = status
        self.playbackIds = playbackIds
        self.newAssetSettings = newAssetSettings
        self.passthrough = passthrough
        self.audioOnly = audioOnly
        self.embeddedSubtitles = embeddedSubtitles
        self.generatedSubtitles = generatedSubtitles
        self.reconnectWindow = reconnectWindow
        self.useSlateForStandardLatency = useSlateForStandardLatency
        self.reconnectSlateUrl = reconnectSlateUrl
        self.reducedLatency = reducedLatency
        self.lowLatency = lowLatency
        self.simulcastTargets = simulcastTargets
        self.latencyMode = latencyMode
        self.test = test
        self.maxContinuousDuration = maxContinuousDuration
        self.srtPassphrase = srtPassphrase
        self.activeIngestProtocol = activeIngestProtocol
        self.meta = meta
    }

    enum CodingKeys: String, CodingKey {
        case id
        case createdAt = "created_at"
        case streamKey = "stream_key"
        case activeAssetId = "active_asset_id"
        case recentAssetIds = "recent_asset_ids"
        case status
        case playbackIds = "playback_ids"
        case newAssetSettings = "new_asset_settings"
        case passthrough
        case audioOnly = "audio_only"
        case embeddedSubtitles = "embedded_subtitles"
        case generatedSubtitles = "generated_subtitles"
        case reconnectWindow = "reconnect_window"
        case useSlateForStandardLatency = "use_slate_for_standard_latency"
        case reconnectSlateUrl = "reconnect_slate_url"
        case reducedLatency = "reduced_latency"
        case lowLatency = "low_latency"
        case simulcastTargets = "simulcast_targets"
        case latencyMode = "latency_mode"
        case test
        case maxContinuousDuration = "max_continuous_duration"
        case srtPassphrase = "srt_passphrase"
        case activeIngestProtocol = "active_ingest_protocol"
        case meta
    }
}
