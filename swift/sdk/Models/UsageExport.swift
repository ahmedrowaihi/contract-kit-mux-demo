import Foundation

public struct UsageExport: Codable {
    public let date: Date
    public let fileSize: Int
    public let downloadUrl: String
    public let downloadUrlExpiresAt: Int

    public init(
        date: Date,
        fileSize: Int,
        downloadUrl: String,
        downloadUrlExpiresAt: Int
    ) {
        self.date = date
        self.fileSize = fileSize
        self.downloadUrl = downloadUrl
        self.downloadUrlExpiresAt = downloadUrlExpiresAt
    }

    enum CodingKeys: String, CodingKey {
        case date
        case fileSize = "file_size"
        case downloadUrl = "download_url"
        case downloadUrlExpiresAt = "download_url_expires_at"
    }
}
