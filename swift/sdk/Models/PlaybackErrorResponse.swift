import Foundation

public struct PlaybackErrorResponse: Codable {
    public let error: PlaybackErrorResponse_Error?
    public let code: Int32?
    public let message: String?

    public init(
        error: PlaybackErrorResponse_Error? = nil,
        code: Int32? = nil,
        message: String? = nil
    ) {
        self.error = error
        self.code = code
        self.message = message
    }
}
