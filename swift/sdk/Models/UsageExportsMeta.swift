import Foundation

public struct UsageExportsMeta: Codable {
    public let page: Int
    public let pages: Int
    public let limit: Int
    public let total: Int

    public init(
        page: Int,
        pages: Int,
        limit: Int,
        total: Int
    ) {
        self.page = page
        self.pages = pages
        self.limit = limit
        self.total = total
    }
}
