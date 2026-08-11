import Foundation

public struct GenerateChaptersBinding: Codable {
    public let referenceId: String
    public let workflow: GenerateChaptersBinding_Workflow
    public let inputs: [String]?
    public let params: GenerateChaptersBindingParameters?

    public init(
        referenceId: String,
        workflow: GenerateChaptersBinding_Workflow,
        inputs: [String]? = nil,
        params: GenerateChaptersBindingParameters? = nil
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
