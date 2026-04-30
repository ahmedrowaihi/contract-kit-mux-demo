import Foundation

public struct StatsCountsErrorResponse: Codable {
    public let error: StatsCountsError

    public init(
        error: StatsCountsError
    ) {
        self.error = error
    }
}
