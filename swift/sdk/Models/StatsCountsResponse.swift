import Foundation

public struct StatsCountsResponse: Codable {
    public let data: StatsCounts

    public init(
        data: StatsCounts
    ) {
        self.data = data
    }
}
