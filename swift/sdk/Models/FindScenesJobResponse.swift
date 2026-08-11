import Foundation

public struct FindScenesJobResponse: Codable {
    public let data: FindScenesJob

    public init(
        data: FindScenesJob
    ) {
        self.data = data
    }
}
