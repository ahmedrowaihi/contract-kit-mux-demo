import Foundation

public struct SummarizeBinding: Codable {
    public let referenceId: String
    public let workflow: SummarizeBinding_Workflow
    public let inputs: [String]?
    public let params: SummarizeBindingParameters?

    public init(
        referenceId: String,
        workflow: SummarizeBinding_Workflow,
        inputs: [String]? = nil,
        params: SummarizeBindingParameters? = nil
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
