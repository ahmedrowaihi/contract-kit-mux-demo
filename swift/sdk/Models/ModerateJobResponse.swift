import Foundation

public struct ModerateJobResponse: Codable {
    public let data: ModerateJob

    public init(
        data: ModerateJob
    ) {
        self.data = data
    }
}
