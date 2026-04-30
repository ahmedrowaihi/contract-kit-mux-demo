import Foundation

public struct CreateTrackRequest: Codable {
    public let url: String
    public let type: CreateTrackRequest_Type
    public let textType: CreateTrackRequest_TextType?
    public let languageCode: String
    public let name: String?
    public let closedCaptions: Bool?
    public let passthrough: String?

    public init(
        url: String,
        type: CreateTrackRequest_Type,
        textType: CreateTrackRequest_TextType? = nil,
        languageCode: String,
        name: String? = nil,
        closedCaptions: Bool? = nil,
        passthrough: String? = nil
    ) {
        self.url = url
        self.type = type
        self.textType = textType
        self.languageCode = languageCode
        self.name = name
        self.closedCaptions = closedCaptions
        self.passthrough = passthrough
    }

    enum CodingKeys: String, CodingKey {
        case url
        case type
        case textType = "text_type"
        case languageCode = "language_code"
        case name
        case closedCaptions = "closed_captions"
        case passthrough
    }
}
