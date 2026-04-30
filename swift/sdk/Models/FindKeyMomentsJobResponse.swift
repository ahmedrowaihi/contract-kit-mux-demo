import Foundation

public struct FindKeyMomentsJobResponse: Codable {
    public let data: FindKeyMomentsJob

    public init(
        data: FindKeyMomentsJob
    ) {
        self.data = data
    }
}
