import Foundation

public struct ExportDate: Codable {
    public let exportDate: Date
    public let files: [ExportFile]

    public init(
        exportDate: Date,
        files: [ExportFile]
    ) {
        self.exportDate = exportDate
        self.files = files
    }

    enum CodingKeys: String, CodingKey {
        case exportDate = "export_date"
        case files
    }
}
