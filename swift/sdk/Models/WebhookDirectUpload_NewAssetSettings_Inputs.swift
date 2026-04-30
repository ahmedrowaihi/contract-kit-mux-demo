import Foundation

public struct WebhookDirectUpload_NewAssetSettings_Inputs: Codable {
    public let url: String?
    public let overlaySettings: WebhookDirectUpload_NewAssetSettings_Inputs_OverlaySettings?
    public let generatedSubtitles: [WebhookDirectUpload_NewAssetSettings_Inputs_GeneratedSubtitles]?
    public let startTime: Double?
    public let endTime: Double?
    public let type: WebhookDirectUpload_NewAssetSettings_Inputs_Type?
    public let textType: WebhookDirectUpload_NewAssetSettings_Inputs_TextType?
    public let languageCode: String?
    public let name: String?
    public let closedCaptions: Bool?
    public let passthrough: String?

    public init(
        url: String? = nil,
        overlaySettings: WebhookDirectUpload_NewAssetSettings_Inputs_OverlaySettings? = nil,
        generatedSubtitles: [WebhookDirectUpload_NewAssetSettings_Inputs_GeneratedSubtitles]? = nil,
        startTime: Double? = nil,
        endTime: Double? = nil,
        type: WebhookDirectUpload_NewAssetSettings_Inputs_Type? = nil,
        textType: WebhookDirectUpload_NewAssetSettings_Inputs_TextType? = nil,
        languageCode: String? = nil,
        name: String? = nil,
        closedCaptions: Bool? = nil,
        passthrough: String? = nil
    ) {
        self.url = url
        self.overlaySettings = overlaySettings
        self.generatedSubtitles = generatedSubtitles
        self.startTime = startTime
        self.endTime = endTime
        self.type = type
        self.textType = textType
        self.languageCode = languageCode
        self.name = name
        self.closedCaptions = closedCaptions
        self.passthrough = passthrough
    }

    enum CodingKeys: String, CodingKey {
        case url
        case overlaySettings = "overlay_settings"
        case generatedSubtitles = "generated_subtitles"
        case startTime = "start_time"
        case endTime = "end_time"
        case type
        case textType = "text_type"
        case languageCode = "language_code"
        case name
        case closedCaptions = "closed_captions"
        case passthrough
    }
}
