import Foundation

public struct SummarizeJobResponse: Codable {
    public let data: SummarizeJob

    public init(
        data: SummarizeJob
    ) {
        self.data = data
    }
}
