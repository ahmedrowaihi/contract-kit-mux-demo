import Foundation

public struct ListUsageExportsResponse: Codable {
    public let data: [UsageExport]
    public let meta: UsageExportsMeta

    public init(
        data: [UsageExport],
        meta: UsageExportsMeta
    ) {
        self.data = data
        self.meta = meta
    }
}
