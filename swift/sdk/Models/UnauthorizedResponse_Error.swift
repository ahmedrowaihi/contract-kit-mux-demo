import Foundation

public struct UnauthorizedResponse_Error: Codable {
    public let type: String
    public let messages: [String]

    public init(
        type: String,
        messages: [String]
    ) {
        self.type = type
        self.messages = messages
    }
}
