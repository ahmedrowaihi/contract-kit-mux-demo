import Foundation

public struct WebhookAssetTrack: Codable {
    public let id: String?
    public let type: WebhookAssetTrack_Type?
    public let duration: Double?
    public let maxWidth: Int64?
    public let maxHeight: Int64?
    public let maxFrameRate: Double?
    public let maxChannels: Int64?
    public let maxChannelLayout: String?
    public let textType: WebhookAssetTrack_TextType?
    public let textSource: WebhookAssetTrack_TextSource?
    public let languageCode: String?
    public let name: String?
    public let closedCaptions: Bool?
    public let passthrough: String?
    public let status: WebhookAssetTrack_Status?
    public let primary: Bool?
    public let autoLanguageConfidence: Double?
    public let assetId: String?
    public let error: WebhookAssetTrack_Error?

    public init(
        id: String? = nil,
        type: WebhookAssetTrack_Type? = nil,
        duration: Double? = nil,
        maxWidth: Int64? = nil,
        maxHeight: Int64? = nil,
        maxFrameRate: Double? = nil,
        maxChannels: Int64? = nil,
        maxChannelLayout: String? = nil,
        textType: WebhookAssetTrack_TextType? = nil,
        textSource: WebhookAssetTrack_TextSource? = nil,
        languageCode: String? = nil,
        name: String? = nil,
        closedCaptions: Bool? = nil,
        passthrough: String? = nil,
        status: WebhookAssetTrack_Status? = nil,
        primary: Bool? = nil,
        autoLanguageConfidence: Double? = nil,
        assetId: String? = nil,
        error: WebhookAssetTrack_Error? = nil
    ) {
        self.id = id
        self.type = type
        self.duration = duration
        self.maxWidth = maxWidth
        self.maxHeight = maxHeight
        self.maxFrameRate = maxFrameRate
        self.maxChannels = maxChannels
        self.maxChannelLayout = maxChannelLayout
        self.textType = textType
        self.textSource = textSource
        self.languageCode = languageCode
        self.name = name
        self.closedCaptions = closedCaptions
        self.passthrough = passthrough
        self.status = status
        self.primary = primary
        self.autoLanguageConfidence = autoLanguageConfidence
        self.assetId = assetId
        self.error = error
    }

    enum CodingKeys: String, CodingKey {
        case id
        case type
        case duration
        case maxWidth = "max_width"
        case maxHeight = "max_height"
        case maxFrameRate = "max_frame_rate"
        case maxChannels = "max_channels"
        case maxChannelLayout = "max_channel_layout"
        case textType = "text_type"
        case textSource = "text_source"
        case languageCode = "language_code"
        case name
        case closedCaptions = "closed_captions"
        case passthrough
        case status
        case primary
        case autoLanguageConfidence = "auto_language_confidence"
        case assetId = "asset_id"
        case error
    }
}
