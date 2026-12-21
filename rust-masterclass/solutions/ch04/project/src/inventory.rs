#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Sku(String);

impl Sku {
    pub fn parse(input: &str) -> Option<Self> {
        let valid = !input.is_empty()
            && input
                .bytes()
                .all(|byte| byte.is_ascii_uppercase() || byte.is_ascii_digit() || byte == b'-');
        valid.then(|| Self(input.to_owned()))
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ItemStatus {
    Active,
    Discontinued,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Item {
    sku: Sku,
    name: String,
    quantity: u32,
    status: ItemStatus,
}

impl Item {
    fn new(sku: Sku, name: String, quantity: u32) -> Self {
        Self {
            sku,
            name,
            quantity,
            status: ItemStatus::Active,
        }
    }

    pub fn sku(&self) -> &Sku {
        &self.sku
    }

    pub fn name(&self) -> &str {
        &self.name
    }

    pub fn quantity(&self) -> u32 {
        self.quantity
    }

    pub fn status(&self) -> ItemStatus {
        self.status
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum InventoryError {
    InvalidSku,
    EmptyName,
    DuplicateSku,
    UnknownSku,
    InvalidQuantity,
    QuantityOverflow,
    InsufficientStock,
    Discontinued,
}

#[derive(Debug)]
pub struct Inventory {
    items: Vec<Item>,
}

impl Inventory {
    // `Default` is introduced in Chapter 06; keep this chapter's constructor explicit.
    #[allow(clippy::new_without_default)]
    pub fn new() -> Self {
        Self { items: Vec::new() }
    }

    pub fn add_item(
        &mut self,
        sku: Sku,
        name: String,
        opening_quantity: u32,
    ) -> Result<(), InventoryError> {
        if self.items.iter().any(|item| item.sku == sku) {
            return Err(InventoryError::DuplicateSku);
        }
        if name.trim().is_empty() {
            return Err(InventoryError::EmptyName);
        }
        self.items.push(Item::new(sku, name, opening_quantity));
        Ok(())
    }

    pub fn receive(&mut self, sku: &Sku, units: u32) -> Result<u32, InventoryError> {
        if units == 0 {
            return Err(InventoryError::InvalidQuantity);
        }
        let item = self.find_mut(sku)?;
        if item.status == ItemStatus::Discontinued {
            return Err(InventoryError::Discontinued);
        }
        item.quantity = item
            .quantity
            .checked_add(units)
            .ok_or(InventoryError::QuantityOverflow)?;
        Ok(item.quantity)
    }

    pub fn sell(&mut self, sku: &Sku, units: u32) -> Result<u32, InventoryError> {
        if units == 0 {
            return Err(InventoryError::InvalidQuantity);
        }
        let item = self.find_mut(sku)?;
        if item.status == ItemStatus::Discontinued {
            return Err(InventoryError::Discontinued);
        }
        if units > item.quantity {
            return Err(InventoryError::InsufficientStock);
        }
        item.quantity -= units;
        Ok(item.quantity)
    }

    pub fn discontinue(&mut self, sku: &Sku) -> Result<(), InventoryError> {
        let item = self.find_mut(sku)?;
        item.status = ItemStatus::Discontinued;
        Ok(())
    }

    pub fn items(&self) -> &[Item] {
        &self.items
    }

    fn find_mut(&mut self, sku: &Sku) -> Result<&mut Item, InventoryError> {
        self.items
            .iter_mut()
            .find(|item| item.sku == *sku)
            .ok_or(InventoryError::UnknownSku)
    }
}
