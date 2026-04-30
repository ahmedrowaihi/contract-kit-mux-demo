import Foundation

public struct ListUploadsResponse: Codable {
    public let data: [Upload]

    public init(
        data: [Upload]
    ) {
        self.data = data
    }
}
