use std::cell::RefCell;
use std::error::Error;
use std::fmt;
use std::rc::{Rc, Weak};

pub type NodeHandle = Rc<RefCell<FsNode>>;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum NodeKind {
    Directory,
    File { size_bytes: u64 },
}

#[derive(Debug)]
pub struct FsNode {
    name: String,
    kind: NodeKind,
    parent: Weak<RefCell<FsNode>>,
    children: Vec<NodeHandle>,
}

impl FsNode {
    pub fn name(&self) -> &str {
        &self.name
    }

    pub fn kind(&self) -> NodeKind {
        self.kind
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum TreeError {
    InvalidName,
    DuplicateName(String),
    ParentNotDirectory,
}

impl fmt::Display for TreeError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::InvalidName => {
                write!(formatter, "node name must be nonempty and contain no slash")
            }
            Self::DuplicateName(name) => write!(formatter, "a child named {name} already exists"),
            Self::ParentNotDirectory => write!(formatter, "files cannot contain child nodes"),
        }
    }
}

impl Error for TreeError {}

pub fn root(name: impl Into<String>) -> Result<NodeHandle, TreeError> {
    let name = name.into();
    validate_name(&name)?;
    Ok(Rc::new(RefCell::new(FsNode {
        name,
        kind: NodeKind::Directory,
        parent: Weak::new(),
        children: Vec::new(),
    })))
}

pub fn add_directory(
    parent: &NodeHandle,
    name: impl Into<String>,
) -> Result<NodeHandle, TreeError> {
    add_node(parent, name.into(), NodeKind::Directory)
}

pub fn add_file(
    parent: &NodeHandle,
    name: impl Into<String>,
    size_bytes: u64,
) -> Result<NodeHandle, TreeError> {
    add_node(parent, name.into(), NodeKind::File { size_bytes })
}

fn add_node(parent: &NodeHandle, name: String, kind: NodeKind) -> Result<NodeHandle, TreeError> {
    validate_name(&name)?;
    let mut parent_node = parent.borrow_mut();
    if parent_node.kind != NodeKind::Directory {
        return Err(TreeError::ParentNotDirectory);
    }
    if parent_node
        .children
        .iter()
        .any(|child| child.borrow().name == name)
    {
        return Err(TreeError::DuplicateName(name));
    }
    let child = Rc::new(RefCell::new(FsNode {
        name,
        kind,
        parent: Rc::downgrade(parent),
        children: Vec::new(),
    }));
    parent_node.children.push(Rc::clone(&child));
    Ok(child)
}

fn validate_name(name: &str) -> Result<(), TreeError> {
    if name.trim().is_empty() || name.contains('/') {
        Err(TreeError::InvalidName)
    } else {
        Ok(())
    }
}

pub fn child_names(node: &NodeHandle) -> Vec<String> {
    node.borrow()
        .children
        .iter()
        .map(|child| child.borrow().name.clone())
        .collect()
}

pub fn parent_name(node: &NodeHandle) -> Option<String> {
    node.borrow()
        .parent
        .upgrade()
        .map(|parent| parent.borrow().name.clone())
}

pub fn path(node: &NodeHandle) -> String {
    let mut names = Vec::new();
    let mut current = Some(Rc::clone(node));
    while let Some(handle) = current {
        let (name, parent) = {
            let node = handle.borrow();
            (node.name.clone(), node.parent.upgrade())
        };
        names.push(name);
        current = parent;
    }
    names.reverse();
    format!("/{}", names.join("/"))
}
