import Foundation

public struct InputSettings: Codable {
    public let url: String?
    public let overlaySettings: InputSettings_OverlaySettings?
    public let generatedSubtitles: [AssetGeneratedSubtitleSettings]?
    public let startTime: Double?
    public let endTime: Double?
    public let type: InputSettings_Type?
    public let textType: InputSettings_TextType?
    public let languageCode: String?
    public let name: String?
    public let closedCaptions: Bool?
    public let passthrough: String?

    public init(
        url: String? = nil,
        overlaySettings: InputSettings_OverlaySettings? = nil,
        generatedSubtitles: [AssetGeneratedSubtitleSettings]? = nil,
        startTime: Double? = nil,
        endTime: Double? = nil,
        type: InputSettings_Type? = nil,
        textType: InputSettings_TextType? = nil,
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
