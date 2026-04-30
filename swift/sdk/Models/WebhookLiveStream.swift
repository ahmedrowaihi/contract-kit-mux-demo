import Foundation

public struct WebhookLiveStream: Codable {
    public let id: String
    public let createdAt: Int32
    public let streamKey: String
    public let activeAssetId: String?
    public let recentAssetIds: [String]?
    public let status: WebhookLiveStream_Status
    public let playbackIds: [WebhookLiveStream_PlaybackIds]?
    public let newAssetSettings: WebhookLiveStream_NewAssetSettings?
    public let passthrough: String?
    public let audioOnly: Bool?
    public let embeddedSubtitles: [WebhookLiveStream_EmbeddedSubtitles]?
    public let generatedSubtitles: [WebhookLiveStream_GeneratedSubtitles]?
    public let reconnectWindow: Float?
    public let useSlateForStandardLatency: Bool?
    public let reconnectSlateUrl: String?
    public let reducedLatency: Bool?
    public let lowLatency: Bool?
    public let simulcastTargets: [WebhookLiveStream_SimulcastTargets]?
    public let latencyMode: WebhookLiveStream_LatencyMode
    public let test: Bool?
    public let maxContinuousDuration: Int32
    public let srtPassphrase: String?
    public let activeIngestProtocol: WebhookLiveStream_ActiveIngestProtocol?
    public let meta: WebhookLiveStream_Meta?
    public let connected: Bool?
    public let recording: Bool?

    public init(
        id: String,
        createdAt: Int32,
        streamKey: String,
        activeAssetId: String? = nil,
        recentAssetIds: [String]? = nil,
        status: WebhookLiveStream_Status,
        playbackIds: [WebhookLiveStream_PlaybackIds]? = nil,
        newAssetSettings: WebhookLiveStream_NewAssetSettings? = nil,
        passthrough: String? = nil,
        audioOnly: Bool? = nil,
        embeddedSubtitles: [WebhookLiveStream_EmbeddedSubtitles]? = nil,
        generatedSubtitles: [WebhookLiveStream_GeneratedSubtitles]? = nil,
        reconnectWindow: Float? = nil,
        useSlateForStandardLatency: Bool? = nil,
        reconnectSlateUrl: String? = nil,
        reducedLatency: Bool? = nil,
        lowLatency: Bool? = nil,
        simulcastTargets: [WebhookLiveStream_SimulcastTargets]? = nil,
        latencyMode: WebhookLiveStream_LatencyMode,
        test: Bool? = nil,
        maxContinuousDuration: Int32,
        srtPassphrase: String? = nil,
        activeIngestProtocol: WebhookLiveStream_ActiveIngestProtocol? = nil,
        meta: WebhookLiveStream_Meta? = nil,
        connected: Bool? = nil,
        recording: Bool? = nil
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
        self.connected = connected
        self.recording = recording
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
        case connected
        case recording
    }
}
