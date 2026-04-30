import Foundation

public struct ErrorResponse_Error: Codable {
    public let type: String
    public let message: String

    public init(
        type: String,
        message: String
    ) {
        self.type = type
        self.message = message
    }
}
