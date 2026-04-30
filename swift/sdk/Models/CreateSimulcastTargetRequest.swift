import Foundation

public struct CreateSimulcastTargetRequest: Codable {
    public let passthrough: String?
    public let streamKey: String?
    public let url: String

    public init(
        passthrough: String? = nil,
        streamKey: String? = nil,
        url: String
    ) {
        self.passthrough = passthrough
        self.streamKey = streamKey
        self.url = url
    }

    enum CodingKeys: String, CodingKey {
        case passthrough
        case streamKey = "stream_key"
        case url
    }
}
