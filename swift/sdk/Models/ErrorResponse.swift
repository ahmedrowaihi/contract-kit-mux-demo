import Foundation

public struct ErrorResponse: Codable {
    public let error: ErrorResponse_Error

    public init(
        error: ErrorResponse_Error
    ) {
        self.error = error
    }
}
