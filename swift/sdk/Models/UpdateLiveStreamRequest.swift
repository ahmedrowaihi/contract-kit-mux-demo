import Foundation

public struct UpdateLiveStreamRequest: Codable {
    public let passthrough: String?
    public let latencyMode: UpdateLiveStreamRequest_LatencyMode?
    public let reconnectWindow: Float?
    public let useSlateForStandardLatency: Bool?
    public let reconnectSlateUrl: String?
    public let maxContinuousDuration: MaxContinuousDuration?
    public let newAssetSettings: UpdateLiveStreamNewAssetSettings?
    public let meta: LiveStreamMetadata?

    public init(
        passthrough: String? = nil,
        latencyMode: UpdateLiveStreamRequest_LatencyMode? = nil,
        reconnectWindow: Float? = nil,
        useSlateForStandardLatency: Bool? = nil,
        reconnectSlateUrl: String? = nil,
        maxContinuousDuration: MaxContinuousDuration? = nil,
        newAssetSettings: UpdateLiveStreamNewAssetSettings? = nil,
        meta: LiveStreamMetadata? = nil
    ) {
        self.passthrough = passthrough
        self.latencyMode = latencyMode
        self.reconnectWindow = reconnectWindow
        self.useSlateForStandardLatency = useSlateForStandardLatency
        self.reconnectSlateUrl = reconnectSlateUrl
        self.maxContinuousDuration = maxContinuousDuration
        self.newAssetSettings = newAssetSettings
        self.meta = meta
    }

    enum CodingKeys: String, CodingKey {
        case passthrough
        case latencyMode = "latency_mode"
        case reconnectWindow = "reconnect_window"
        case useSlateForStandardLatency = "use_slate_for_standard_latency"
        case reconnectSlateUrl = "reconnect_slate_url"
        case maxContinuousDuration = "max_continuous_duration"
        case newAssetSettings = "new_asset_settings"
        case meta
    }
}
