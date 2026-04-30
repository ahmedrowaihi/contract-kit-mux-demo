import Foundation

public struct CancelJobResponse: Codable {
    public let data: JobSummary

    public init(
        data: JobSummary
    ) {
        self.data = data
    }
}
