# Spec Delta

## MODIFIED Requirements

### Requirement: Ordinary writes defer protection checks

Without an explicit minimum, Databasus SHALL leave bucket rules in effect and send no Object Lock configuration, retention or legal hold requests during upload. It SHALL bind the original destination without inferring a deadline. Protection checks SHALL run when removal is considered, even if the storage settings have changed.

#### Scenario: The bucket protects ordinary uploads

- **WHEN** an ordinary upload inherits retention or a legal hold and the writer cannot inspect protection
- **THEN** the upload can succeed with no protection lookup or invented deadline
- **AND** removal follows the restricted policy rules in `storage-file-cleanup` and stops on any known active protection
