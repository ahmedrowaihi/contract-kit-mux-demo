import Foundation

public struct GenerateChaptersJobResponse: Codable {
    public let data: GenerateChaptersJob

    public init(
        data: GenerateChaptersJob
    ) {
        self.data = data
    }
}
