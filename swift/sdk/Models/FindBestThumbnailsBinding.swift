import Foundation

public struct FindBestThumbnailsBinding: Codable {
    public let referenceId: String
    public let workflow: FindBestThumbnailsBinding_Workflow
    public let inputs: [String]?
    public let params: FindBestThumbnailsBindingParameters?

    public init(
        referenceId: String,
        workflow: FindBestThumbnailsBinding_Workflow,
        inputs: [String]? = nil,
        params: FindBestThumbnailsBindingParameters? = nil
    ) {
        self.referenceId = referenceId
        self.workflow = workflow
        self.inputs = inputs
        self.params = params
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case workflow
        case inputs
        case params
    }
}
