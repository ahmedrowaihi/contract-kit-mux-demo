import Foundation

public struct InputInfo: Codable {
    public let settings: InputSettings?
    public let file: InputFile?

    public init(
        settings: InputSettings? = nil,
        file: InputFile? = nil
    ) {
        self.settings = settings
        self.file = file
    }
}
