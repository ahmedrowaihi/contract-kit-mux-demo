import Foundation

public protocol EditCaptionsAPI {
    /// POST /robots/v0/jobs/edit-captions
    func createEditCaptionsJob(
        body: CreateEditCaptionsJobRequest,
        options: RequestOptions
    ) async throws -> EditCaptionsJobResponse

    /// POST /robots/v0/jobs/edit-captions
    func createEditCaptionsJobWithResponse(
        body: CreateEditCaptionsJobRequest,
        options: RequestOptions
    ) async throws -> (EditCaptionsJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/edit-captions/{JOB_ID}
    func getEditCaptionsJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> EditCaptionsJobResponse

    /// GET /robots/v0/jobs/edit-captions/{JOB_ID}
    func getEditCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (EditCaptionsJobResponse, HTTPURLResponse)
}
