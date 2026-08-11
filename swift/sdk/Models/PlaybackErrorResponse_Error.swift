import Foundation

public struct PlaybackErrorResponse_Error: Codable {
    public let message: String
    public let messages: [String]?
    public let type: String?
    public let code: Int32?

    public init(
        message: String,
        messages: [String]? = nil,
        type: String? = nil,
        code: Int32? = nil
    ) {
        self.message = message
        self.messages = messages
        self.type = type
        self.code = code
    }
}
