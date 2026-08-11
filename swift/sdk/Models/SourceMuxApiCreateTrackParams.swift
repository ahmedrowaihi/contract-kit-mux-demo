import Foundation

public struct SourceMuxApiCreateTrackParams: Codable {
    public let url: String
    public let languageCode: String
    public let type: SourceMuxApiCreateTrackParams_Type

    public init(
        url: String,
        languageCode: String,
        type: SourceMuxApiCreateTrackParams_Type
    ) {
        self.url = url
        self.languageCode = languageCode
        self.type = type
    }

    enum CodingKeys: String, CodingKey {
        case url
        case languageCode = "language_code"
        case type
    }
}
