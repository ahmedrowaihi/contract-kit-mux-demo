import Foundation

public struct ExportFile: Codable {
    public let version: Int32
    public let type: String
    public let path: String

    public init(
        version: Int32,
        type: String,
        path: String
    ) {
        self.version = version
        self.type = type
        self.path = path
    }
}
