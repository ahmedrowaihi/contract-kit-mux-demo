import Foundation

public struct RateLimitedResponse: Codable {
    public let errors: [String]

    public init(
        errors: [String]
    ) {
        self.errors = errors
    }
}
