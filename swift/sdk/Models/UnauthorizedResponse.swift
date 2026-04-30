import Foundation

public struct UnauthorizedResponse: Codable {
    public let error: UnauthorizedResponse_Error

    public init(
        error: UnauthorizedResponse_Error
    ) {
        self.error = error
    }
}
