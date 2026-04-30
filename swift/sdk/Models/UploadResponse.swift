import Foundation

public struct UploadResponse: Codable {
    public let data: Upload

    public init(
        data: Upload
    ) {
        self.data = data
    }
}
